package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqldrv "github.com/go-sql-driver/mysql"
)

// MySQL is the production Store. All datetime comparisons happen inside SQL
// (UNIX_TIMESTAMP / NOW()) so the app and the database cannot disagree about a
// timezone conversion the way two independent time.Time values would.
type MySQL struct {
	db *sql.DB
}

var _ Store = (*MySQL)(nil)

// OpenMySQL opens the pool and verifies it can reach the server.
func OpenMySQL(dsn string) (*MySQL, error) {
	cfg, err := mysqldrv.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql dsn: %w", err)
	}
	// Every model scans DATETIME into string because the PHP contract returns
	// "YYYY-MM-DD HH:MM:SS". parseTime=true turns those into RFC3339
	// ("2026-01-02T03:04:05+08:00"), silently changing the API response.
	if cfg.ParseTime {
		return nil, errors.New("mysql dsn must not set parseTime=true: DATETIME is returned as \"YYYY-MM-DD HH:MM:SS\" strings")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("mysql ping: %w", err)
	}
	return &MySQL{db: db}, nil
}

// Close releases the pool.
func (m *MySQL) Close() error { return m.db.Close() }

const userColumns = "id, username, password, nickname, COALESCE(email, ''), email_verified, avatar, bio, role, is_active, created_at, COALESCE(tags, '')"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Nickname, &u.Email,
		&u.EmailVerified, &u.Avatar, &u.Bio, &u.Role, &u.IsActive, &u.CreatedAt, &u.Tags); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (m *MySQL) FindUserByLogin(ctx context.Context, login string) (*User, error) {
	const q = "SELECT " + userColumns + " FROM users WHERE username = ? OR (email <> '' AND email = ?) LIMIT 1"
	return scanUser(m.db.QueryRowContext(ctx, q, login, login))
}

func (m *MySQL) FindUserByToken(ctx context.Context, token string) (*User, error) {
	const sessionUserColumns = "u.id, u.username, u.password, u.nickname, COALESCE(u.email, ''), u.email_verified, u.avatar, u.bio, u.role, u.is_active, u.created_at, COALESCE(u.tags, '')"
	const viaSession = "SELECT " + sessionUserColumns + " FROM sessions s JOIN users u ON s.user_id = u.id WHERE s.token = ? AND u.is_active = 1 LIMIT 1"
	u, err := scanUser(m.db.QueryRowContext(ctx, viaSession, token))
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	const viaUserToken = "SELECT " + userColumns + " FROM users WHERE token = ? AND is_active = 1 LIMIT 1"
	return scanUser(m.db.QueryRowContext(ctx, viaUserToken, token))
}

func (m *MySQL) FindUserByID(ctx context.Context, id int64) (*User, error) {
	const q = "SELECT " + userColumns + " FROM users WHERE id = ? LIMIT 1"
	return scanUser(m.db.QueryRowContext(ctx, q, id))
}

func (m *MySQL) CreateUser(ctx context.Context, u NewUser) (int64, error) {
	const q = `INSERT INTO users
	  (username, password, nickname, email, email_verified, avatar, role, is_active, bio, tags, last_login_at)
	  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`
	var email any
	if u.Email != "" {
		email = u.Email
	}
	res, err := m.db.ExecContext(ctx, q, u.Username, u.PasswordHash, u.Nickname, email,
		u.EmailVerified, u.Avatar, u.Role, u.IsActive, u.Bio, u.Tags)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateUserToken(ctx context.Context, id int64, token string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET token = ?, last_login_at = NOW() WHERE id = ?", token, id)
	return err
}

// ResetUserPassword consumes the reset code and replaces every credential in
// one transaction. If any step fails the code stays unused, so the user can
// retry with the same email code.
func (m *MySQL) ResetUserPassword(ctx context.Context, userID int64, passwordHash string, codeID int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock order: email_codes row, then sessions, then users. DeleteUser uses
	// the same sessions-before-users order, so a concurrent admin delete cannot
	// deadlock against a reset. The conditional update also rejects a code a
	// racing request already consumed or one that expired since the pre-check.
	res, err := tx.ExecContext(ctx,
		"UPDATE email_codes SET used = 1 WHERE id = ? AND used = 0 AND expires_at > NOW()", codeID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	var one int
	if err := tx.QueryRowContext(ctx, "SELECT 1 FROM users WHERE id = ? FOR UPDATE", userID).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET password = ?, token = NULL WHERE id = ?", passwordHash, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) CreateSession(ctx context.Context, userID int64, token string) error {
	_, err := m.db.ExecContext(ctx, "INSERT INTO sessions (user_id, token) VALUES (?, ?)", userID, token)
	return err
}

func (m *MySQL) DeleteSessionByToken(ctx context.Context, token string) error {
	_, err := m.db.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
	return err
}

func (m *MySQL) ClearUserTokenIfMatch(ctx context.Context, token string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET token = NULL WHERE token = ?", token)
	return err
}

func (m *MySQL) PushNotification(ctx context.Context, userID int64, title, content, typ string) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT INTO notifications (user_id, title, content, type, link) VALUES (?, ?, ?, ?, '')",
		userID, title, content, typ)
	return err
}

func (m *MySQL) EmailExists(ctx context.Context, email string) (bool, error) {
	return m.exists(ctx, "SELECT 1 FROM users WHERE email = ? LIMIT 1", email)
}

func (m *MySQL) UsernameExists(ctx context.Context, username string) (bool, error) {
	return m.exists(ctx, "SELECT 1 FROM users WHERE username = ? LIMIT 1", username)
}

func (m *MySQL) exists(ctx context.Context, q string, arg any) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx, q, arg).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) LastEmailCodeAt(ctx context.Context, email, purpose string) (time.Time, bool, error) {
	const q = "SELECT UNIX_TIMESTAMP(created_at) FROM email_codes WHERE email = ? AND purpose = ? ORDER BY id DESC LIMIT 1"
	var ts int64
	err := m.db.QueryRowContext(ctx, q, email, purpose).Scan(&ts)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return time.Unix(ts, 0), true, nil
}

func (m *MySQL) CountEmailCodesSince(ctx context.Context, email, purpose string, since time.Time) (int, error) {
	const q = "SELECT COUNT(*) FROM email_codes WHERE email = ? AND purpose = ? AND UNIX_TIMESTAMP(created_at) > ?"
	var n int
	err := m.db.QueryRowContext(ctx, q, email, purpose, since.Unix()).Scan(&n)
	return n, err
}

// CountEmailCodeTriesSince sums the wrong-attempt counters of the codes issued
// to an email in a purpose inside the window.
func (m *MySQL) CountEmailCodeTriesSince(ctx context.Context, email, purpose string, since time.Time) (int, error) {
	const q = "SELECT COALESCE(SUM(tries), 0) FROM email_codes WHERE email = ? AND purpose = ? AND UNIX_TIMESTAMP(created_at) > ?"
	var n int
	err := m.db.QueryRowContext(ctx, q, email, purpose, since.Unix()).Scan(&n)
	return n, err
}

func (m *MySQL) CountEmailCodesByIPSince(ctx context.Context, ip string, since time.Time) (int, error) {
	const q = "SELECT COUNT(*) FROM email_codes WHERE ip = ? AND UNIX_TIMESTAMP(created_at) > ?"
	var n int
	err := m.db.QueryRowContext(ctx, q, ip, since.Unix()).Scan(&n)
	return n, err
}

func (m *MySQL) InsertEmailCode(ctx context.Context, c EmailCode) error {
	const q = "INSERT INTO email_codes (email, code, purpose, ip, expires_at) VALUES (?, ?, ?, ?, FROM_UNIXTIME(?))"
	_, err := m.db.ExecContext(ctx, q, c.Email, c.Code, c.Purpose, c.IP, c.ExpiresAt.Unix())
	return err
}

func (m *MySQL) ActiveEmailCode(ctx context.Context, email, purpose string) (*EmailCode, error) {
	const q = `SELECT id, email, code, purpose, tries, used, ip, UNIX_TIMESTAMP(expires_at)
	  FROM email_codes WHERE email = ? AND purpose = ? AND used = 0 AND expires_at > NOW()
	  ORDER BY id DESC LIMIT 1`
	var c EmailCode
	var expires int64
	err := m.db.QueryRowContext(ctx, q, email, purpose).Scan(
		&c.ID, &c.Email, &c.Code, &c.Purpose, &c.Tries, &c.Used, &c.IP, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.ExpiresAt = time.Unix(expires, 0)
	return &c, nil
}

func (m *MySQL) IncrementEmailCodeTries(ctx context.Context, id int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE email_codes SET tries = tries + 1 WHERE id = ?", id)
	return err
}

func (m *MySQL) MarkEmailCodeUsed(ctx context.Context, id int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE email_codes SET used = 1 WHERE id = ?", id)
	return err
}

func (m *MySQL) InsertCaptcha(ctx context.Context, token, code, ip string, expiresAt time.Time) error {
	const q = "INSERT INTO captcha_codes (token, code, ip, used, expires_at) VALUES (?, ?, ?, 0, FROM_UNIXTIME(?))"
	if _, err := m.db.ExecContext(ctx, q, token, code, ip, expiresAt.Unix()); err != nil {
		return err
	}
	// Opportunistic cleanup, exactly like captcha_generate() in PHP.
	_, _ = m.db.ExecContext(ctx, "DELETE FROM captcha_codes WHERE expires_at < DATE_SUB(NOW(), INTERVAL 1 HOUR)")
	return nil
}

func (m *MySQL) ConsumeCaptcha(ctx context.Context, token, code string) (bool, error) {
	// Consume first, compare second: a wrong guess burns the captcha, matching
	// captcha_check() in api.php.
	res, err := m.db.ExecContext(ctx,
		"UPDATE captcha_codes SET used = 1 WHERE token = ? AND used = 0 AND expires_at > NOW()", token)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return false, err
	}
	var stored string
	if err := m.db.QueryRowContext(ctx, "SELECT code FROM captcha_codes WHERE token = ?", token).Scan(&stored); err != nil {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(code), stored), nil
}
