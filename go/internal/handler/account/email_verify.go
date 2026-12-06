package accounthandler

import (
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) emailVerify(c *httpapi.Ctx) error {
	if c.User == nil {
		return httpapi.NewError(401, "登录已失效")
	}
	ctx := c.R.Context()
	email := strings.TrimSpace(c.String("email", ""))
	code := strings.TrimSpace(c.String("code", ""))
	if !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	if code == "" {
		return httpapi.BadRequest("请输入验证码")
	}

	active, err := a.store.ActiveEmailCode(ctx, email, "verify")
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("验证码错误或已过期")
	}
	if err != nil {
		return internal(c, err)
	}
	if active.Tries >= 5 {
		return httpapi.BadRequest("验证码错误次数过多, 请重新获取")
	}
	if subtle.ConstantTimeCompare([]byte(active.Code), []byte(code)) != 1 {
		if err := a.store.IncrementEmailCodeTries(ctx, active.ID); err != nil {
			return internal(c, err)
		}
		return httpapi.BadRequest("验证码错误或已过期")
	}
	// The code is burned before the uniqueness check, as in PHP.
	if err := a.store.MarkEmailCodeUsed(ctx, active.ID); err != nil {
		return internal(c, err)
	}
	used, err := a.profile.EmailUsedByOther(ctx, email, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	if used {
		return httpapi.BadRequest("该邮箱已被其他账号使用")
	}
	if err := a.profile.UpdateUserEmail(ctx, c.User.ID, email); err != nil {
		return internal(c, err)
	}
	if qqAvatar := auth.QQAvatarFromEmail(email); qqAvatar != "" {
		if err := a.profile.SetAvatarIfEmpty(ctx, c.User.ID, qqAvatar); err != nil {
			return internal(c, err)
		}
	}
	if err := a.store.PushNotification(ctx, c.User.ID, "邮箱验证成功",
		"你的邮箱 "+email+" 已验证成功, 可用于找回密码。", "system"); err != nil {
		c.Log.Warn("verify notification", "request_id", c.RequestID, "user_id", c.User.ID, "error", err)
	}
	u, err := a.store.FindUserByID(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"user": userPublic(u)})
	return nil
}
