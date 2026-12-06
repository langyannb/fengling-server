package accounthandler

import (
	"strings"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) userUpdate(c *httpapi.Ctx) error {
	if c.User == nil {
		return httpapi.NewError(401, "登录已失效")
	}
	var nickname, bio, avatar *string

	if c.Has("nickname") {
		v := strings.TrimSpace(c.String("nickname", ""))
		if v == "" {
			return httpapi.BadRequest("昵称不能为空")
		}
		if auth.NicknameTooLong(v) {
			return httpapi.BadRequest("昵称不能超过 20 个字")
		}
		nickname = &v
	}
	if c.Has("bio") {
		v := strings.TrimSpace(c.String("bio", ""))
		if auth.BioTooLong(v) {
			return httpapi.BadRequest("简介不能超过 100 个字")
		}
		bio = &v
	}
	if c.Has("avatar") {
		v := strings.TrimSpace(c.String("avatar", ""))
		if v != "" && !hasHTTPPrefix(v) {
			return httpapi.BadRequest("头像地址不合法")
		}
		avatar = &v
	}
	if nickname == nil && bio == nil && avatar == nil {
		return httpapi.BadRequest("没有需要更新的内容")
	}

	ctx := c.R.Context()
	if err := a.profile.UpdateUserProfile(ctx, c.User.ID, nickname, bio, avatar); err != nil {
		return internal(c, err)
	}
	u, err := a.store.FindUserByID(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(userPublic(u))
	return nil
}
