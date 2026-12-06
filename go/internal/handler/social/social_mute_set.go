package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) muteSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	muted := int64(0)
	if c.Int("muted", 0) == 1 {
		muted = 1
	}
	if err := a.social.SetGroupMute(ctx, gid, c.User.ID, muted == 1); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"group_id": gid, "muted": muted})
	return nil
}
