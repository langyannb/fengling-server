package socialhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) members(c *httpapi.Ctx) error {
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
	page := c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := c.Int("page_size", 30)
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 60 {
		pageSize = 60
	}
	offset := (page - 1) * pageSize
	rows, total, err := a.social.ListMembers(ctx, gid, strings.TrimSpace(c.String("keyword", "")), offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]memberResp, 0, len(rows))
	for _, m := range rows {
		mute, err := a.profile.UserMuteState(ctx, m.ID, gid)
		if err != nil {
			return internal(c, err)
		}
		list = append(list, toMemberResp(m, mute))
	}
	isMember := 0
	if c.User != nil {
		ok, err := a.social.IsMember(ctx, gid, c.User.ID)
		if err != nil {
			return internal(c, err)
		}
		if ok {
			isMember = 1
		}
	}
	memberCount, _, err := a.social.GroupCounts(ctx, []int64{gid})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"list": list, "page": page, "page_size": pageSize, "total": total,
		"is_member": isMember, "member_count": memberCount[gid],
	})
	return nil
}
