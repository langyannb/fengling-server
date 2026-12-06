package pmhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) read(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cid := int64(c.Int("conv_id", 0))
	if cid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	conv, err := a.pm.GetConversation(ctx, cid)
	if err != nil {
		return internal(c, err)
	}
	if conv == nil || (conv.UserA != c.User.ID && conv.UserB != c.User.ID) {
		return httpapi.BadRequest("会话不存在")
	}
	lastID := int64(c.Int("last_id", 0))
	if lastID <= 0 {
		lastID, err = a.pm.LatestPMMessageID(ctx, cid)
		if err != nil {
			return internal(c, err)
		}
	}
	stored, err := a.pm.SetPMRead(ctx, c.User.ID, cid, lastID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true, "conv_id": cid, "last_read_id": stored})
	return nil
}
