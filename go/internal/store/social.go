package store

import (
	"context"
	"fmt"
	"time"
)

// Group is one social_groups row plus the aggregates the public API exposes.
// Aggregates are filled by the handler from SocialStore primitives.
type Group struct {
	ID            int64
	Name          string
	Icon          string
	Description   string
	Notice        string
	SortOrder     int64
	IsActive      int64
	AllMuted      int64
	CreatedAt     string
	MemberCount   int64
	MessageCount  int64
	IsMember      int64
	Muted         int64
	Unread        int64
	FirstUnreadID int64
	AtMe          int64
	AtMeFirst     int64
	AtAll         int64
	AtAllFirst    int64
	LastMessage   *LastMessage
}

type LastMessage struct {
	ID            int64
	UserID        int64
	Nickname      string
	Username      string
	Content       string
	Image         string
	MsgType       string
	Video         string
	VideoW        int64
	VideoH        int64
	VideoDuration int64
	CreatedAt     string
}

type GroupAdmin struct {
	ID       int64
	Nickname *string
	Username string
}

type Member struct {
	ID         int64
	Username   string
	Nickname   string
	Avatar     string
	Tags       string
	GroupRole  string
	JoinedAt   string
	GlobalRole string
}

type Unread struct {
	Count   int
	FirstID int64
}

type Mention struct {
	AtMe       int64
	AtMeFirst  int64
	AtAll      int64
	AtAllFirst int64
}

// Message is a social_messages row joined with its sender's public fields.
type Message struct {
	ID            int64
	GroupID       int64
	GroupName     string
	UserID        int64
	Nickname      string
	Username      string
	Avatar        string
	Role          string
	Tags          string
	Content       string
	Image         string
	ImageW        int64
	ImageH        int64
	Video         string
	VideoW        int64
	VideoH        int64
	VideoDuration int64
	VideoSize     int64
	AtUsers       string
	QuoteID       int64
	MsgType       string
	IsRecalled    int64
	CreatedAt     string
}

type MessageQuery struct {
	GroupID  int64
	AfterID  int64
	BeforeID int64
	AroundID int64
	Limit    int
}

type Quote struct {
	Nickname string
	Content  string
}

type GroupImage struct {
	ID        int64
	UserID    int64
	Nickname  string
	Username  string
	Avatar    string
	Image     string
	ImageW    int64
	ImageH    int64
	CreatedAt string
}

// NewMessage is social_send's insert shape.
type NewMessage struct {
	GroupID       int64
	UserID        int64
	Content       string
	Image         string
	ImageW        int64
	ImageH        int64
	Video         string
	VideoW        int64
	VideoH        int64
	VideoDuration int64
	VideoSize     int64
	AtUsers       string
	QuoteID       int64
	MsgType       string
}

type SentMessage struct {
	ID        int64
	GroupID   int64
	CreatedAt string
	AtAll     int64
	QuoteID   int64
}

type UserMuteInput struct {
	UserID    int64
	GroupID   int64
	UntilAt   *string
	Reason    string
	CreatedBy int64
}

// SocialStore is the group-chat domain's data access contract.
type SocialStore interface {
	ListActiveGroups(ctx context.Context) ([]Group, error)
	GetGroup(ctx context.Context, id int64) (*Group, error)
	GroupAdmins(ctx context.Context, groupID int64) ([]GroupAdmin, error)
	// GroupCounts returns member counts and non-recalled message counts.
	GroupCounts(ctx context.Context, groupIDs []int64) (members, messages map[int64]int64, err error)

	MemberGroupIDs(ctx context.Context, userID int64) (map[int64]bool, error)
	MutedGroupIDs(ctx context.Context, userID int64) (map[int64]bool, error)
	UnreadMap(ctx context.Context, userID int64) (map[int64]Unread, error)
	MentionMap(ctx context.Context, userID int64) (map[int64]Mention, error)
	LastMessages(ctx context.Context, groupIDs []int64) (map[int64]*LastMessage, error)

	ListMessages(ctx context.Context, q MessageQuery) ([]Message, error)
	CountMessagesBefore(ctx context.Context, groupID, id int64) (int, error)
	QuoteMessages(ctx context.Context, ids []int64) (map[int64]Quote, error)

	GroupMemberIDs(ctx context.Context, groupID, excludeUserID int64) ([]int64, error)
	ListMembers(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]Member, int, error)
	IsMember(ctx context.Context, groupID, userID int64) (bool, error)
	MutedUserIDs(ctx context.Context, groupID int64) (map[int64]bool, error)

	ListImages(ctx context.Context, groupID int64, offset, limit int) ([]GroupImage, int, error)

	LatestMessageID(ctx context.Context, groupID int64) (int64, error)
	SetRead(ctx context.Context, userID, groupID, lastID int64) (int64, error)
	FindClientMessage(ctx context.Context, userID int64, clientMsgID string) (*SentMessage, error)
	SaveClientMessage(ctx context.Context, userID int64, clientMsgID string, msg SentMessage) error
	LastUserMessageAt(ctx context.Context, userID, groupID int64) (string, bool, error)
	QuoteExists(ctx context.Context, messageID, groupID int64) (bool, error)

	InsertGroupMessage(ctx context.Context, m NewMessage) (int64, error)
	InsertSystemMessage(ctx context.Context, groupID, userID int64, content string) (int64, error)
	GetMessageMeta(ctx context.Context, id int64) (*MessageMeta, error)
	RecallMessage(ctx context.Context, id, by int64) error

	JoinGroup(ctx context.Context, groupID, userID int64, role string) (bool, error)
	LeaveGroup(ctx context.Context, groupID, userID int64) (bool, error)
	SetAllMuted(ctx context.Context, groupID, muted int64) error
	SetGroupNotice(ctx context.Context, groupID int64, notice string) error
	SetGroupMute(ctx context.Context, groupID, userID int64, muted bool) error

	UpsertUserMute(ctx context.Context, in UserMuteInput) error
	DeleteUserMute(ctx context.Context, userID, groupID int64) (int64, error)

	MergeNotification(ctx context.Context, userID int64, title, content, typ, link string) error
	PushNotificationLink(ctx context.Context, userID int64, title, content, typ, link string) error
	GetSetting(ctx context.Context, key string) (string, bool, error)
}

// MessageMeta is what social_recall needs before touching a message.
type MessageMeta struct {
	ID         int64
	GroupID    int64
	ConvID     int64
	UserID     int64
	IsRecalled int64
	CreatedAt  string
}

// Notification is one notifications row (memory store and list responses).
type Notification struct {
	ID        int64
	UserID    int64
	Title     string
	Content   string
	Type      string
	Link      string
	IsRead    int64
	CreatedAt string
}

// LeftText mirrors mute_left_text(): 永久 / 剩余 N 天|小时|分钟.
func (m *MuteState) LeftText(now time.Time) string {
	if m == nil {
		return ""
	}
	if m.UntilAt == nil {
		return "永久"
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", *m.UntilAt, time.Local)
	if err != nil {
		return ""
	}
	left := t.Unix() - now.Unix()
	if left <= 0 {
		return ""
	}
	switch {
	case left >= 86400:
		return fmt.Sprintf("剩余 %d 天", maxInt64(1, int64(left/86400)))
	case left >= 3600:
		return fmt.Sprintf("剩余 %d 小时", maxInt64(1, int64(left/3600)))
	default:
		return fmt.Sprintf("剩余 %d 分钟", maxInt64(1, int64((left+59)/60)))
	}
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
