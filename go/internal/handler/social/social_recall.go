package socialhandler

import (
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) recall(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	meta, err := a.social.GetMessageMeta(ctx, id)
	if err != nil {
		return internal(c, err)
	}
	if meta == nil {
		return httpapi.BadRequest("消息不存在")
	}
	if meta.IsRecalled == 1 {
		return httpapi.BadRequest("消息已经撤回了")
	}
	isAdmin := c.User.IsAdmin()
	mine := meta.UserID == c.User.ID
	if !isAdmin && !mine {
		return httpapi.NewError(403, "没有权限撤回这条消息")
	}
	if !isAdmin {
		created, err := time.ParseInLocation("2006-01-02 15:04:05", meta.CreatedAt, time.Local)
		if err != nil || created.Before(time.Now().Add(-5*time.Minute)) {
			return httpapi.BadRequest("只能撤回 5 分钟内的消息")
		}
	}
	if err := a.social.RecallMessage(ctx, id, c.User.ID); err != nil {
		return internal(c, err)
	}
	a.notifier.RecallGroup(ctx, id, meta.GroupID, c.User.ID)
	c.OK(map[string]any{"ok": true})
	return nil
}
