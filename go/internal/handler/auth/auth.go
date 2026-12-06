// Package authhandler implements the auth domain actions: login, register,
// send_code, user_me, logout and captcha.
package authhandler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

// CodeSender delivers email verification codes (mailer.Mailer in production).
type CodeSender interface {
	SendCode(to, code, purpose string) error
}

type api struct {
	sender CodeSender
}

// Register attaches the seven implemented auth actions. Every name already
// exists in the OpenAPI contract, so a typo panics at startup.
func Register(r *httpapi.Registry, sender CodeSender) {
	a := &api{sender: sender}
	r.Register("login", a.login)
	r.Register("register", a.register)
	r.Register("reset_password", a.resetPassword)
	r.Register("send_code", a.sendCode)
	r.Register("user_me", a.userMe)
	r.Register("logout", a.logout)
	r.Register("captcha", a.captcha)
}

type publicUser struct {
	ID            int64    `json:"id"`
	Username      string   `json:"username"`
	Nickname      string   `json:"nickname"`
	Email         string   `json:"email"`
	EmailVerified int      `json:"email_verified"`
	Avatar        string   `json:"avatar"`
	Bio           string   `json:"bio"`
	Role          string   `json:"role"`
	IsActive      int      `json:"is_active"`
	CreatedAt     string   `json:"created_at"`
	Tags          []string `json:"tags"`
}

func userPublic(u *store.User) publicUser {
	return publicUser{
		ID:            u.ID,
		Username:      u.Username,
		Nickname:      u.Nickname,
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		Avatar:        u.Avatar,
		Bio:           u.Bio,
		Role:          u.Role,
		IsActive:      u.IsActive,
		CreatedAt:     u.CreatedAt,
		Tags:          splitTags(u.Tags),
	}
}

func splitTags(raw string) []string {
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func (a *api) login(c *httpapi.Ctx) error {
	username := strings.TrimSpace(c.String("username", ""))
	password := c.String("password", "")
	if username == "" || password == "" {
		return httpapi.BadRequest("用户名和密码不能为空")
	}
	u, err := c.Store.FindUserByLogin(c.R.Context(), username)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("用户名或密码错误")
	}
	if err != nil {
		return internal(c, err)
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return httpapi.BadRequest("用户名或密码错误")
	}
	if u.IsActive != 1 {
		return httpapi.NewError(403, "账号已被封禁, 请联系管理员")
	}
	token, err := auth.NewToken()
	if err != nil {
		return internal(c, err)
	}
	if err := c.Store.UpdateUserToken(c.R.Context(), u.ID, token); err != nil {
		return internal(c, err)
	}
	// PHP ignores a failed sessions insert and still trusts users.token.
	if err := c.Store.CreateSession(c.R.Context(), u.ID, token); err != nil {
		c.Log.Warn("create session", "request_id", c.RequestID, "user_id", u.ID, "error", err)
	}
	c.OK(map[string]any{"token": token, "user": userPublic(u)})
	return nil
}

func (a *api) register(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	username := strings.TrimSpace(c.String("username", ""))
	password := c.String("password", "")
	nickname := strings.TrimSpace(c.String("nickname", ""))
	email := strings.TrimSpace(c.String("email", ""))
	code := strings.TrimSpace(c.String("code", ""))

	if !auth.ValidUsername(username) {
		return httpapi.BadRequest("用户名只能包含字母数字下划线(3-20位)")
	}
	if len(password) < 6 {
		return httpapi.BadRequest("密码至少 6 位")
	}
	if !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	if nickname == "" {
		nickname = username
	}
	if auth.NicknameTooLong(nickname) {
		return httpapi.BadRequest("昵称不能超过 20 个字")
	}
	exists, err := c.Store.UsernameExists(ctx, username)
	if err != nil {
		return internal(c, err)
	}
	if exists {
		return httpapi.BadRequest("用户名已存在")
	}
	exists, err = c.Store.EmailExists(ctx, email)
	if err != nil {
		return internal(c, err)
	}
	if exists {
		return httpapi.BadRequest("该邮箱已被注册")
	}

	active, err := c.Store.ActiveEmailCode(ctx, email, "register")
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
		_ = c.Store.IncrementEmailCodeTries(ctx, active.ID)
		return httpapi.BadRequest("验证码错误或已过期")
	}
	if err := c.Store.MarkEmailCodeUsed(ctx, active.ID); err != nil {
		return internal(c, err)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return internal(c, err)
	}
	userID, err := c.Store.CreateUser(ctx, store.NewUser{
		Username:      username,
		PasswordHash:  hash,
		Nickname:      nickname,
		Email:         email,
		EmailVerified: 1,
		Avatar:        auth.QQAvatarFromEmail(email),
		Role:          "user",
		IsActive:      1,
	})
	if err != nil {
		return internal(c, err)
	}
	token, err := auth.NewToken()
	if err != nil {
		return internal(c, err)
	}
	if err := c.Store.UpdateUserToken(ctx, userID, token); err != nil {
		return internal(c, err)
	}
	if err := c.Store.CreateSession(ctx, userID, token); err != nil {
		c.Log.Warn("create session", "request_id", c.RequestID, "user_id", userID, "error", err)
	}
	u, err := c.Store.FindUserByID(ctx, userID)
	if err != nil {
		return internal(c, err)
	}
	if err := c.Store.PushNotification(ctx, userID, "欢迎加入风铃分享库",
		"你好, "+nickname+"!\n账号已创建成功, 邮箱已验证。\n可到「我的 - 社交」参与群组聊天, 有问题欢迎在群里反馈。", "system"); err != nil {
		c.Log.Warn("welcome notification", "request_id", c.RequestID, "user_id", userID, "error", err)
	}
	c.OK(map[string]any{"token": token, "user": userPublic(u)})
	return nil
}

func (a *api) sendCode(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	email := strings.TrimSpace(c.String("email", ""))
	purpose := "register"
	if c.String("purpose", "register") == "reset" {
		purpose = "reset"
	}
	ok, err := c.Store.ConsumeCaptcha(ctx, c.String("captcha_token", ""), c.String("captcha_code", ""))
	if err != nil {
		return internal(c, err)
	}
	if !ok {
		return httpapi.BadRequest("图形验证码错误或已过期")
	}
	if !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	exists, err := c.Store.EmailExists(ctx, email)
	if err != nil {
		return internal(c, err)
	}
	if purpose == "register" && exists {
		return httpapi.BadRequest("该邮箱已被注册")
	}
	if purpose == "reset" && !exists {
		return httpapi.BadRequest("该邮箱尚未注册")
	}
	last, found, err := c.Store.LastEmailCodeAt(ctx, email, purpose)
	if err != nil {
		return internal(c, err)
	}
	if found && time.Since(last) < 60*time.Second {
		return httpapi.BadRequest("发送太频繁, 请 60 秒后再试")
	}
	n, err := c.Store.CountEmailCodesSince(ctx, email, purpose, time.Now().Add(-24*time.Hour))
	if err != nil {
		return internal(c, err)
	}
	if n >= 10 {
		return httpapi.BadRequest("今日发送次数已达上限")
	}
	n, err = c.Store.CountEmailCodesByIPSince(ctx, c.IP, time.Now().Add(-time.Hour))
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
	if err := c.Store.InsertEmailCode(ctx, store.EmailCode{
		Email:     email,
		Code:      code,
		Purpose:   purpose,
		IP:        c.IP,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}); err != nil {
		return internal(c, err)
	}
	if a.sender == nil {
		return httpapi.BadRequest("邮件发送失败, 请稍后重试")
	}
	if err := a.sender.SendCode(email, code, purpose); err != nil {
		c.Log.Error("send mail", "request_id", c.RequestID, "email", email, "error", err)
		return httpapi.BadRequest("邮件发送失败, 请稍后重试")
	}
	c.OK(map[string]int{"expires_in": 300})
	return nil
}

// resetPassword consumes a send_code?purpose=reset code: it sets the new
// password and invalidates every session in one store transaction.
func (a *api) resetPassword(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	email := strings.TrimSpace(c.String("email", ""))
	code := strings.TrimSpace(c.String("code", ""))
	password := c.String("new_password", "")

	if !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	if len(password) < 6 {
		return httpapi.BadRequest("密码至少 6 位")
	}
	// Same disclosure as send_code's reset branch: the address is already known
	// to be registered by then, so saying so here leaks nothing new.
	u, err := c.Store.FindUserByLogin(ctx, email)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("该邮箱尚未注册")
	}
	if err != nil {
		return internal(c, err)
	}

	// Brute-force guard: at most 5 wrong codes per email per 10 minutes. The
	// counter lives on email_codes.tries, so a fresh code starts at zero.
	tries, err := c.Store.CountEmailCodeTriesSince(ctx, email, "reset", time.Now().Add(-10*time.Minute))
	if err != nil {
		return internal(c, err)
	}
	if tries >= 5 {
		return httpapi.BadRequest("验证码错误次数过多, 请重新获取")
	}

	active, err := c.Store.ActiveEmailCode(ctx, email, "reset")
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("验证码错误或已过期")
	}
	if err != nil {
		return internal(c, err)
	}
	if subtle.ConstantTimeCompare([]byte(active.Code), []byte(code)) != 1 {
		_ = c.Store.IncrementEmailCodeTries(ctx, active.ID)
		return httpapi.BadRequest("验证码错误或已过期")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return internal(c, err)
	}
	// The code is consumed inside the same transaction as the password change:
	// a failure leaves it unused so the user can retry with the same code.
	// ErrNotFound means a racing request already consumed it.
	if err := c.Store.ResetUserPassword(ctx, u.ID, hash, active.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return httpapi.BadRequest("验证码错误或已过期")
		}
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func sixDigits() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (a *api) userMe(c *httpapi.Ctx) error {
	// AuthRequired guarantees c.User; keep the guard for direct unit calls.
	if c.User == nil {
		return httpapi.NewError(401, "登录已失效")
	}
	c.OK(userPublic(c.User))
	return nil
}

func (a *api) logout(c *httpapi.Ctx) error {
	// Contract pitfall: logout reads only body/query token, never Authorization.
	token := c.String("token", "")
	if token != "" {
		ctx := c.R.Context()
		if err := c.Store.DeleteSessionByToken(ctx, token); err != nil {
			return internal(c, err)
		}
		if err := c.Store.ClearUserTokenIfMatch(ctx, token); err != nil {
			return internal(c, err)
		}
	}
	c.OK(nil)
	return nil
}

type captchaData struct {
	Token     string `json:"token"`
	Image     string `json:"image"`
	ExpiresIn int    `json:"expires_in"`
}

func (a *api) captcha(c *httpapi.Ctx) error {
	code := auth.NewCaptchaCode()
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return internal(c, err)
	}
	token := hex.EncodeToString(raw)
	if err := c.Store.InsertCaptcha(c.R.Context(), token, code, c.IP, time.Now().Add(180*time.Second)); err != nil {
		return internal(c, err)
	}
	png, err := auth.CaptchaPNG(code)
	if err != nil {
		return internal(c, err)
	}
	c.OK(captchaData{
		Token:     token,
		Image:     "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		ExpiresIn: 180,
	})
	return nil
}
