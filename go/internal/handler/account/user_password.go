package accounthandler

import (
	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) userPassword(c *httpapi.Ctx) error {
	if c.User == nil {
		return httpapi.NewError(401, "登录已失效")
	}
	oldPassword := c.String("old_password", "")
	newPassword := c.String("new_password", "")
	// PHP uses strlen(), i.e. bytes, for the 6-character minimum.
	if len(newPassword) < 6 {
		return httpapi.BadRequest("密码至少 6 位")
	}
	if !auth.CheckPassword(c.User.PasswordHash, oldPassword) {
		return httpapi.BadRequest("原密码不正确")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return internal(c, err)
	}
	// PHP only updates users.password: existing sessions/tokens stay valid.
	if err := a.profile.UpdateUserPassword(c.R.Context(), c.User.ID, hash); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
