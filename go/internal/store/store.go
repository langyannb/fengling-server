// Package store is the only place that talks SQL. Handlers depend on the
// Store interface, so tests (and a memory mode for local development) never
// need a MySQL server.
package store

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a lookup finds no row.
var ErrNotFound = errors.New("store: not found")

// User is the users table as the API sees it. created_at stays a string
// because the PHP contract returns "YYYY-MM-DD HH:MM:SS" without a timezone.
type User struct {
	ID            int64
	Username      string
	PasswordHash  string
	Nickname      string
	Email         string
	EmailVerified int
	Avatar        string
	Bio           string
	Role          string
	IsActive      int
	CreatedAt     string
	Tags          string
}

// IsAdmin reports whether the user may call admin_* actions.
func (u *User) IsAdmin() bool { return u != nil && u.Role == "admin" }

// NewUser is the insert shape used by register.
type NewUser struct {
	Username      string
	PasswordHash  string
	Nickname      string
	Email         string // empty is stored as NULL
	EmailVerified int
	Avatar        string
	Role          string
	IsActive      int
	Bio           string
	Tags          string
}

// EmailCode mirrors the email_codes table; only the fields auth needs.
type EmailCode struct {
	ID        int64
	Email     string
	Code      string
	Purpose   string
	Tries     int
	Used      int
	IP        string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Store is the auth domain's data access contract. Later domains add their
// own interfaces next to this one instead of growing a god interface.
type Store interface {
	// users and sessions
	FindUserByLogin(ctx context.Context, login string) (*User, error)
	FindUserByToken(ctx context.Context, token string) (*User, error)
	FindUserByID(ctx context.Context, id int64) (*User, error)
	CreateUser(ctx context.Context, u NewUser) (int64, error)
	UpdateUserToken(ctx context.Context, id int64, token string) error
	// ResetUserPassword atomically consumes the reset code and replaces every
	// credential: the code's used flag, the password hash, users.token and all
	// sessions rows commit or roll back together.
	ResetUserPassword(ctx context.Context, userID int64, passwordHash string, codeID int64) error
	CreateSession(ctx context.Context, userID int64, token string) error
	DeleteSessionByToken(ctx context.Context, token string) error
	ClearUserTokenIfMatch(ctx context.Context, token string) error
	PushNotification(ctx context.Context, userID int64, title, content, typ string) error

	// email codes
	EmailExists(ctx context.Context, email string) (bool, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
	LastEmailCodeAt(ctx context.Context, email, purpose string) (time.Time, bool, error)
	CountEmailCodesSince(ctx context.Context, email, purpose string, since time.Time) (int, error)
	CountEmailCodeTriesSince(ctx context.Context, email, purpose string, since time.Time) (int, error)
	CountEmailCodesByIPSince(ctx context.Context, ip string, since time.Time) (int, error)
	InsertEmailCode(ctx context.Context, c EmailCode) error
	ActiveEmailCode(ctx context.Context, email, purpose string) (*EmailCode, error)
	IncrementEmailCodeTries(ctx context.Context, id int64) error
	MarkEmailCodeUsed(ctx context.Context, id int64) error

	// captcha (one-time: checking consumes it whether or not the code matches)
	InsertCaptcha(ctx context.Context, token, code, ip string, expiresAt time.Time) error
	ConsumeCaptcha(ctx context.Context, token, code string) (bool, error)
}
