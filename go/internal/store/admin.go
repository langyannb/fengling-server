package store

import "context"

// AdminGroupUpdate uses nil for fields the caller did not submit; only
// non-nil fields are written (B9 deliberate change from PHP's half-overwrite).
type AdminGroupUpdate struct {
	Name        *string
	Icon        *string
	Description *string
	Notice      *string
	SortOrder   *int64
	IsActive    *int64
	AllMuted    *int64
}

type NewGroup struct {
	Name        string
	Icon        string
	Description string
	Notice      string
	SortOrder   int64
	IsActive    int64
	AllMuted    int64
}

type AdminNotification struct {
	ID        int64
	UserID    int64
	Title     string
	Content   string
	Type      string
	Link      string
	IsRead    int64
	CreatedAt string
	Nickname  *string
	Username  *string
	UserName  string
}

type AdminPMConversation struct {
	ID            int64
	LastMessageID int64
	UserA         UserBrief
	UserB         UserBrief
	MessageCount  int64
	LastContent   string
	LastImage     string
	LastAt        string
	CreatedAt     string
}

type AdminPMMessage struct {
	ID         int64
	ConvID     int64
	FromUser   int64
	ToUser     int64
	FromName   string
	ToName     string
	Content    string
	Image      string
	MsgType    string
	Video      string
	IsRecalled int64
	CreatedAt  string
}

type AdminStore interface {
	ListAllGroups(ctx context.Context) ([]Group, error)
	AdminGroupCounts(ctx context.Context, groupIDs []int64) (members, messages map[int64]int64, err error)
	GroupNameExists(ctx context.Context, name string, excludeID int64) (bool, error)
	CreateGroup(ctx context.Context, g NewGroup) (int64, error)
	UpdateGroup(ctx context.Context, id int64, u AdminGroupUpdate) error
	DeleteGroup(ctx context.Context, id int64) error

	ListAdminMessages(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]Message, int, error)
	DeleteSocialMessage(ctx context.Context, id int64) (bool, error)
	ClearSocialMessages(ctx context.Context, groupID *int64, keyword string) (int, error)

	ActiveUserIDs(ctx context.Context) ([]int64, error)
	ListAdminNotifications(ctx context.Context, keyword string, offset, limit int) ([]AdminNotification, int, error)
	DeleteNotificationByID(ctx context.Context, id int64) (bool, error)
	ClearNotifications(ctx context.Context) (int, error)

	AdminPMConversations(ctx context.Context, keyword string, offset, limit int) ([]AdminPMConversation, int, error)
	AdminPMMessages(ctx context.Context, convID int64, keyword string, offset, limit int) ([]AdminPMMessage, int, error)
	DeletePMMessage(ctx context.Context, id int64) (bool, error)
	ClearPMConversation(ctx context.Context, convID int64) (int, error)

	SetUserTags(ctx context.Context, userID int64, tags string) error
	AllUserTags(ctx context.Context) ([]string, error)
	SetSettingValue(ctx context.Context, key, value string) error
}
