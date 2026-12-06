package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) read(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	lastID := int64(c.Int("last_id", 0))
	if lastID <= 0 {
		lastID, err = a.social.LatestMessageID(ctx, gid)
		if err != nil {
			return internal(c, err)
		}
	}
	stored, err := a.social.SetRead(ctx, c.User.ID, gid, lastID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true, "last_read_id": stored})
	return nil
}
