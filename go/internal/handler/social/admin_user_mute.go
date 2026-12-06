package socialhandler

import (
	"errors"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) userMute(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := int64(c.Int("user_id", 0))
	gid := int64(c.Int("group_id", 0))
	minutes := c.Int("minutes", 60)
	reason := strings.TrimSpace(c.String("reason", ""))
	if len([]rune(reason)) > 60 {
		return httpapi.BadRequest("禁言原因不能超过 60 个字")
	}
	u, err := a.store.FindUserByID(ctx, uid)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("用户不存在")
	}
	if err != nil {
		return internal(c, err)
	}
	if u.Role == "admin" {
		return httpapi.BadRequest("不能禁言管理员")
	}

	groupName := ""
	if gid > 0 {
		g, err := a.social.GetGroup(ctx, gid)
		if err != nil {
			return internal(c, err)
		}
		if g == nil || g.IsActive != 1 {
			return httpapi.BadRequest("群组不存在或已停用")
		}
		groupName = g.Name
	}
	if minutes < 0 {
		minutes = 0
	}
	if minutes > 432000 {
		minutes = 432000
	}
	var until *string
	if minutes > 0 {
		v := time.Now().Add(time.Duration(minutes) * time.Minute).Format("2006-01-02 15:04:05")
		until = &v
	}
	if err := a.social.UpsertUserMute(ctx, store.UserMuteInput{
		UserID: uid, GroupID: gid, UntilAt: until, Reason: reason, CreatedBy: c.User.ID,
	}); err != nil {
		return internal(c, err)
	}
	leftText := (&store.MuteState{UntilAt: until}).LeftText(time.Now())

	prefix := "全站"
	if groupName != "" {
		prefix = "在「" + groupName + "」"
	}
	content := prefix + "被管理员禁言"
	if leftText != "" {
		content += ", " + leftText
	}
	if reason != "" {
		content += ", 原因: " + reason
	}
	if err := a.store.PushNotification(ctx, uid, "你已被禁言", content, "admin"); err != nil {
		c.Log.Warn("mute notification", "request_id", c.RequestID, "user_id", uid, "error", err)
	}
	untilStr := ""
	if until != nil {
		untilStr = *until
	}
	c.OK(map[string]any{
		"user_id": uid, "group_id": gid, "until_at": untilStr,
		"left_text": leftText, "reason": reason,
	})
	return nil
}
