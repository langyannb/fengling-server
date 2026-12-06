package accounthandler

import (
	"strings"
	"time"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type emailVerifySendResp struct {
	OK        bool   `json:"ok"`
	Email     string `json:"email"`
	ExpiresIn int    `json:"expires_in"`
}

func (a *api) emailVerifySend(c *httpapi.Ctx) error {
	if c.User == nil {
		return httpapi.NewError(401, "登录已失效")
	}
	ctx := c.R.Context()
	// Captcha is consumed before any validation, exactly like captcha_check().
	ok, err := a.store.ConsumeCaptcha(ctx, c.String("captcha_token", ""), c.String("captcha_code", ""))
	if err != nil {
		return internal(c, err)
	}
	if !ok {
		return httpapi.BadRequest("图形验证码错误或已过期")
	}

	email := strings.TrimSpace(c.String("email", ""))
	if email == "" {
		email = strings.TrimSpace(c.User.Email)
	}
	if !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	used, err := a.profile.EmailUsedByOther(ctx, email, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	if used {
		return httpapi.BadRequest("该邮箱已被其他账号使用")
	}

	last, found, err := a.store.LastEmailCodeAt(ctx, email, "verify")
	if err != nil {
		return internal(c, err)
	}
	if found && time.Since(last) < 60*time.Second {
		return httpapi.BadRequest("发送太频繁, 请 60 秒后再试")
	}
	n, err := a.store.CountEmailCodesByIPSince(ctx, c.IP, time.Now().Add(-time.Hour))
	if err != nil {
		return internal(c, err)
	}
	if n >= 20 {
		return httpapi.BadRequest("操作过于频繁, 请稍后再试")
	}

	code, err := sixDigits()
	if err != nil {
		return internal(c, err)
	}
	if err := a.store.InsertEmailCode(ctx, store.EmailCode{
		Email:     email,
		Code:      code,
		Purpose:   "verify",
		IP:        c.IP,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}); err != nil {
		return internal(c, err)
	}
	if a.sender == nil {
		return httpapi.BadRequest("邮件发送失败, 请稍后重试")
	}
	if err := a.sender.SendCode(email, code, "verify"); err != nil {
		c.Log.Error("send mail", "request_id", c.RequestID, "email", email, "error", err)
		return httpapi.BadRequest("邮件发送失败, 请稍后重试")
	}
	c.OK(emailVerifySendResp{OK: true, Email: email, ExpiresIn: 300})
	return nil
}
