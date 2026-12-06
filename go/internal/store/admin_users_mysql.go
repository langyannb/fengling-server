package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ AdminUserStore = (*MySQL)(nil)

func (m *MySQL) ListAdminUsers(ctx context.Context, f AdminUserFilter) ([]AdminUserRow, int, error) {
	var (
		where []string
		args  []any
	)
	if f.Keyword != "" {
		where = append(where, "(username LIKE ? OR nickname LIKE ? OR email LIKE ? OR tags LIKE ?)")
		like := "%" + f.Keyword + "%"
		args = append(args, like, like, like, like)
	}
	if f.Role == "user" || f.Role == "admin" {
		where = append(where, "role = ?")
		args = append(args, f.Role)
	}
	if f.IsActive != nil {
		where = append(where, "is_active = ?")
		args = append(args, *f.IsActive)
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := "SELECT " + userColumns + ", COALESCE(lottery_quota, -1) FROM users" + cond +
		" ORDER BY id ASC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AdminUserRow{}
	for rows.Next() {
		var r AdminUserRow
		if err := rows.Scan(&r.ID, &r.Username, &r.PasswordHash, &r.Nickname, &r.Email,
			&r.EmailVerified, &r.Avatar, &r.Bio, &r.Role, &r.IsActive, &r.CreatedAt, &r.Tags,
			&r.LotteryQuota); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (m *MySQL) UsernameTaken(ctx context.Context, username string, excludeID int64) (bool, error) {
	return m.userTaken(ctx, "SELECT 1 FROM users WHERE username = ? AND id <> ? LIMIT 1", username, excludeID)
}

func (m *MySQL) EmailTaken(ctx context.Context, email string, excludeID int64) (bool, error) {
	if email == "" {
		return false, nil
	}
	return m.userTaken(ctx, "SELECT 1 FROM users WHERE email = ? AND id <> ? LIMIT 1", email, excludeID)
}

func (m *MySQL) userTaken(ctx context.Context, q, value string, excludeID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx, q, value, excludeID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) AdminUpdateUser(ctx context.Context, id int64, u AdminUserUpdate) error {
	sets := []string{"username = ?", "nickname = ?", "email = ?", "role = ?", "is_active = ?", "bio = ?"}
	args := []any{u.Username, u.Nickname, nullableStringPtr(u.Email), u.Role, u.IsActive, u.Bio}
	if u.PasswordHash != "" {
		sets = append(sets, "password = ?")
		args = append(args, u.PasswordHash)
	}
	if u.ResetEmailVerified {
		sets = append(sets, "email_verified = 0")
	}
	if u.Avatar != nil {
		sets = append(sets, "avatar = ?")
		args = append(args, *u.Avatar)
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE users SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteUser(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) CountActiveAdmins(ctx context.Context) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE role = 'admin' AND is_active = 1").Scan(&n)
	return n, err
}
