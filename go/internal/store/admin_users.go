package store

import "context"

// AdminUserFilter is the admin_users query.
type AdminUserFilter struct {
	Keyword  string
	Role     string
	IsActive *int
	Offset   int
	Limit    int
}

// AdminUserRow is a users row plus its lottery quota (admin_users only).
type AdminUserRow struct {
	User
	LotteryQuota int
}

// AdminUserUpdate is a full-field admin edit; empty optional values mean
// "leave as is" is decided by the handler, not here.
type AdminUserUpdate struct {
	Username           string
	Nickname           string
	Email              *string
	Role               string
	IsActive           int
	Bio                string
	PasswordHash       string
	ResetEmailVerified bool
	Avatar             *string
}

// AdminUserStore backs admin_users / admin_user_save / admin_user_delete.
type AdminUserStore interface {
	ListAdminUsers(ctx context.Context, f AdminUserFilter) ([]AdminUserRow, int, error)
	UsernameTaken(ctx context.Context, username string, excludeID int64) (bool, error)
	EmailTaken(ctx context.Context, email string, excludeID int64) (bool, error)
	AdminUpdateUser(ctx context.Context, id int64, u AdminUserUpdate) error
	DeleteUser(ctx context.Context, id int64) error
	CountActiveAdmins(ctx context.Context) (int, error)
}
