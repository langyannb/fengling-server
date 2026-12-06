package socialhandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) group(c *httpapi.Ctx) error {
	gid := int64(c.Int("id", 0))
	g, err := a.social.GetGroup(c.R.Context(), gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	var uid int64
	if c.User != nil {
		uid = c.User.ID
	}
	views, err := a.buildGroups(c.R.Context(), []store.Group{*g}, uid)
	if err != nil {
		return internal(c, err)
	}
	admins, err := a.social.GroupAdmins(c.R.Context(), gid)
	if err != nil {
		return internal(c, err)
	}
	adminOut := make([]groupAdminResp, 0, len(admins))
	for _, ad := range admins {
		adminOut = append(adminOut, groupAdminResp{ID: ad.ID, Nickname: ad.Nickname, Username: ad.Username})
	}
	c.OK(groupDetailResp{Group: views[0], Notice: g.Notice, Admins: adminOut})
	return nil
}
