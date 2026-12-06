package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) allMuteSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	if gid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil {
		return httpapi.BadRequest("群组不存在")
	}
	muted := int64(0)
	if c.Int("muted", 0) == 1 {
		muted = 1
	}
	if err := a.social.SetAllMuted(ctx, gid, muted); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"group_id": gid, "all_muted": muted})
	return nil
}
