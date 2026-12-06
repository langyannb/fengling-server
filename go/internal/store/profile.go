package store

import "context"

// MuteState mirrors one social_user_mutes row (group_id=0 means site-wide).
type MuteState struct {
	ID      int64
	GroupID int64
	UntilAt *string // nil = permanent
	Reason  string
}

// ProfileStore covers account settings and the read-only social relations
// user_profile exposes. It stays separate from Store like ContentStore does.
type ProfileStore interface {
	UpdateUserProfile(ctx context.Context, id int64, nickname, bio, avatar *string) error
	UpdateUserPassword(ctx context.Context, id int64, passwordHash string) error
	EmailUsedByOther(ctx context.Context, email string, userID int64) (bool, error)
	UpdateUserEmail(ctx context.Context, id int64, email string) error
	SetAvatarIfEmpty(ctx context.Context, id int64, avatar string) error

	CountUserMessages(ctx context.Context, userID int64) (int, error)
	CountSameGroups(ctx context.Context, a, b int64) (int, error)
	FindConversationID(ctx context.Context, a, b int64) (int64, error)
	UserMuteState(ctx context.Context, userID, groupID int64) (*MuteState, error)
}
