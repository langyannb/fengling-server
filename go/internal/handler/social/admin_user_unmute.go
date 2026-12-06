package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) userUnmute(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := int64(c.Int("user_id", 0))
	gid := int64(c.Int("group_id", 0))
	if uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	removed, err := a.social.DeleteUserMute(ctx, uid, gid)
	if err != nil {
		return internal(c, err)
	}
	if removed > 0 {
		if err := a.store.PushNotification(ctx, uid, "禁言已解除",
			"管理员已解除你的禁言, 现在可以正常发言", "admin"); err != nil {
			c.Log.Warn("unmute notification", "request_id", c.RequestID, "user_id", uid, "error", err)
		}
	}
	c.OK(map[string]any{"user_id": uid, "group_id": gid, "removed": removed})
	return nil
}
