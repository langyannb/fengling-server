package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) leave(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	if gid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	removed, err := a.social.LeaveGroup(ctx, gid, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	if !removed {
		return httpapi.BadRequest("你还不是群成员")
	}
	if _, err := a.social.InsertSystemMessage(ctx, gid, c.User.ID,
		displayName(c.User.ID, c.User.Nickname, c.User.Username)+"退出了群聊"); err != nil {
		return internal(c, err)
	}
	memberCount, _, err := a.social.GroupCounts(ctx, []int64{gid})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"group_id": gid, "left": 1, "member_count": memberCount[gid]})
	return nil
}
