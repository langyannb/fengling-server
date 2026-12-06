package store

import "context"

// UserBrief is user_brief(): nickname already falls back to username in the API.
type UserBrief struct {
	ID       int64
	Username string
	Nickname string
	Avatar   string
	Tags     string
}

type PMConversation struct {
	ID            int64
	UserA         int64
	UserB         int64
	LastMessageID int64
	LastAt        string
	CreatedAt     string
	Other         UserBrief
}

type PMMessage struct {
	ID            int64
	ConvID        int64
	FromUser      int64
	ToUser        int64
	Content       string
	Image         string
	ImageW        int64
	ImageH        int64
	Video         string
	VideoW        int64
	VideoH        int64
	VideoDuration int64
	VideoSize     int64
	MsgType       string
	IsRecalled    int64
	CreatedAt     string
}

type PMMessageQuery struct {
	ConvID   int64
	BeforeID int64
	AfterID  int64
	AroundID int64
	Limit    int
}

type NewPMMessage struct {
	ConvID        int64
	FromUser      int64
	ToUser        int64
	Content       string
	Image         string
	ImageW        int64
	ImageH        int64
	Video         string
	VideoW        int64
	VideoH        int64
	VideoDuration int64
	VideoSize     int64
	MsgType       string
}

type SentPM struct {
	ID        int64
	ConvID    int64
	CreatedAt string
}

// PMStore is the private-message domain's data access contract.
type PMStore interface {
	ListConversations(ctx context.Context, userID int64) ([]PMConversation, error)
	GetConversation(ctx context.Context, id int64) (*PMConversation, error)
	EnsureConversation(ctx context.Context, a, b int64) (int64, error)
	PMUnreadMap(ctx context.Context, userID int64) (map[int64]Unread, error)
	PMessagesByIDs(ctx context.Context, ids []int64) (map[int64]PMMessage, error)

	ListPMMessages(ctx context.Context, q PMMessageQuery) ([]PMMessage, error)
	CountPMMessagesBefore(ctx context.Context, convID, id int64) (int, error)
	LatestPMMessageID(ctx context.Context, convID int64) (int64, error)

	FindPMClientMessage(ctx context.Context, userID int64, clientMsgID string) (*SentPM, error)
	SavePMClientMessage(ctx context.Context, userID int64, clientMsgID string, sent SentPM) error
	LastUserPMMessageAt(ctx context.Context, userID int64) (string, bool, error)
	InsertPMMessage(ctx context.Context, m NewPMMessage) (int64, error)
	UpdateConversationLast(ctx context.Context, convID, messageID int64) error
	GetPMMessageMeta(ctx context.Context, id int64) (*MessageMeta, error)
	RecallPMMessage(ctx context.Context, id, by int64) error
	SetPMRead(ctx context.Context, userID, convID, lastID int64) (int64, error)
	MergeNotification(ctx context.Context, userID int64, title, content, typ, link string) error
	GetSetting(ctx context.Context, key string) (string, bool, error)
}
