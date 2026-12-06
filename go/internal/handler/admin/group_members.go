package adminhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

type adminMemberResp struct {
	ID         int64    `json:"id"`
	Username   string   `json:"username"`
	Nickname   string   `json:"nickname"`
	Avatar     string   `json:"avatar"`
	Tags       []string `json:"tags"`
	Role       string   `json:"role"`
	GroupRole  string   `json:"group_role"`
	JoinedAt   string   `json:"joined_at"`
	GlobalRole string   `json:"global_role"`
	IsAdmin    int64    `json:"is_admin"`
}

func (a *api) groupMembers(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := intParam(c, "group_id", 0)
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
	page, pageSize, offset := paged(c, 60, 30)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	rows, total, err := a.social.ListMembers(ctx, gid, keyword, offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]adminMemberResp, 0, len(rows))
	for _, m := range rows {
		nick := strings.TrimSpace(m.Nickname)
		if nick == "" {
			nick = m.Username
		}
		global := m.GlobalRole
		if global == "" {
			global = "user"
		}
		list = append(list, adminMemberResp{
			ID: m.ID, Username: m.Username, Nickname: nick, Avatar: m.Avatar,
			Tags: tagArray(m.Tags), Role: m.GroupRole, GroupRole: m.GroupRole,
			JoinedAt: m.JoinedAt, GlobalRole: global, IsAdmin: boolInt(global == "admin"),
		})
	}
	c.OK(map[string]any{"list": list, "page": page, "page_size": pageSize, "total": total})
	return nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (a *api) groupMemberRemove(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := intParam(c, "group_id", 0)
	uid := intParam(c, "user_id", 0)
	if gid <= 0 || uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	removed, err := a.social.LeaveGroup(ctx, gid, uid)
	if err != nil {
		return internal(c, err)
	}
	if !removed {
		return httpapi.BadRequest("成员不存在")
	}
	members, _, err := a.social.GroupCounts(ctx, []int64{gid})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"group_id": gid, "user_id": uid, "removed": 1, "member_count": members[gid]})
	return nil
}
