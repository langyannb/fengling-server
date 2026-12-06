package accounthandler

import (
	"errors"
	"fmt"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type userProfileResp struct {
	ID               int64    `json:"id"`
	Username         string   `json:"username"`
	Nickname         string   `json:"nickname"`
	Avatar           string   `json:"avatar"`
	Bio              string   `json:"bio"`
	Role             string   `json:"role"`
	CreatedAt        string   `json:"created_at"`
	MessageCount     int      `json:"message_count"`
	SameGroups       int      `json:"same_groups"`
	IsMe             int      `json:"is_me"`
	CanChat          int      `json:"can_chat"`
	ConvID           int64    `json:"conv_id"`
	Tags             []string `json:"tags"`
	GroupID          int64    `json:"group_id"`
	Muted            int      `json:"muted"`
	MuteLeft         string   `json:"mute_left"`
	MuteReason       string   `json:"mute_reason"`
	GlobalMuted      int      `json:"global_muted"`
	GlobalMuteLeft   string   `json:"global_mute_left"`
	GlobalMuteReason string   `json:"global_mute_reason"`
	IsAdminMe        int      `json:"is_admin_me"`
	CanMute          int      `json:"can_mute"`
}

func (a *api) userProfile(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := int64(c.Int("user_id", 0))
	gid := int64(c.Int("group_id", 0))
	if uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	u, err := a.store.FindUserByID(ctx, uid)
	if errors.Is(err, store.ErrNotFound) || (err == nil && u.IsActive != 1) {
		return httpapi.BadRequest("用户不存在")
	}
	if err != nil {
		return internal(c, err)
	}

	msgCount, err := a.profile.CountUserMessages(ctx, uid)
	if err != nil {
		return internal(c, err)
	}
	sameGroups := 0
	convID := int64(0)
	isMe := 0
	if c.User != nil {
		if c.User.ID == uid {
			isMe = 1
		}
		sameGroups, err = a.profile.CountSameGroups(ctx, uid, c.User.ID)
		if err != nil {
			return internal(c, err)
		}
		if isMe == 0 {
			convID, err = a.profile.FindConversationID(ctx, c.User.ID, uid)
			if err != nil {
				return internal(c, err)
			}
		}
	}

	mute, err := a.profile.UserMuteState(ctx, uid, gid)
	if err != nil {
		return internal(c, err)
	}
	globalMute := mute
	if gid != 0 {
		globalMute, err = a.profile.UserMuteState(ctx, uid, 0)
		if err != nil {
			return internal(c, err)
		}
	}
	isAdminMe := 0
	if c.User != nil && c.User.Role == "admin" {
		isAdminMe = 1
	}
	canMute := 0
	if isAdminMe == 1 && isMe == 0 && u.Role != "admin" {
		canMute = 1
	}
	canChat := 0
	if c.User != nil && isMe == 0 {
		canChat = 1
	}

	nickname := u.Nickname
	if nickname == "" {
		nickname = u.Username
	}
	c.OK(userProfileResp{
		ID:               u.ID,
		Username:         u.Username,
		Nickname:         nickname,
		Avatar:           u.Avatar,
		Bio:              u.Bio,
		Role:             u.Role,
		CreatedAt:        u.CreatedAt,
		MessageCount:     msgCount,
		SameGroups:       sameGroups,
		IsMe:             isMe,
		CanChat:          canChat,
		ConvID:           convID,
		Tags:             userTags(u.Tags),
		GroupID:          gid,
		Muted:            muteFlag(mute),
		MuteLeft:         muteLeftText(mute),
		MuteReason:       muteReason(mute),
		GlobalMuted:      muteFlag(globalMute),
		GlobalMuteLeft:   muteLeftText(globalMute),
		GlobalMuteReason: muteReason(globalMute),
		IsAdminMe:        isAdminMe,
		CanMute:          canMute,
	})
	return nil
}

func muteFlag(m *store.MuteState) int {
	if m == nil {
		return 0
	}
	return 1
}

func muteReason(m *store.MuteState) string {
	if m == nil {
		return ""
	}
	return m.Reason
}

// muteLeftText mirrors mute_left_text(): 永久 / 剩余 N 天|小时|分钟.
func muteLeftText(m *store.MuteState) string {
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
	left := t.Unix() - time.Now().Unix()
	if left <= 0 {
		return ""
	}
	switch {
	case left >= 86400:
		return fmt.Sprintf("剩余 %d 天", maxInt(1, int(left/86400)))
	case left >= 3600:
		return fmt.Sprintf("剩余 %d 小时", maxInt(1, int(left/3600)))
	default:
		return fmt.Sprintf("剩余 %d 分钟", maxInt(1, int((left+59)/60)))
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
