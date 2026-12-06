// Package adminusershandler implements admin_users / admin_user_save /
// admin_user_delete.
package adminusershandler

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/auth"
	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store store.Store
	admin store.AdminUserStore
	lotto store.LotteryStore
}

func Register(r *httpapi.Registry, st store.Store) {
	as, ok := st.(store.AdminUserStore)
	if !ok {
		panic("store does not implement store.AdminUserStore")
	}
	ls, ok := st.(store.LotteryStore)
	if !ok {
		panic("store does not implement store.LotteryStore")
	}
	a := &api{store: st, admin: as, lotto: ls}
	r.Register("admin_users", a.list)
	r.Register("admin_user_save", a.save)
	r.Register("admin_user_delete", a.delete)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("admin users error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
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

type adminUser struct {
	publicUser
	LotteryQuota int `json:"lottery_quota"`
	LotteryDrawn int `json:"lottery_drawn"`
	LotteryLeft  int `json:"lottery_left"`
}

func userPublic(u *store.User) publicUser {
	return publicUser{
		ID: u.ID, Username: u.Username, Nickname: u.Nickname, Email: u.Email,
		EmailVerified: u.EmailVerified, Avatar: u.Avatar, Bio: u.Bio, Role: u.Role,
		IsActive: u.IsActive, CreatedAt: u.CreatedAt, Tags: userTags(u.Tags),
	}
}

// userTags mirrors user_tags_arr(): at most 5 unique tags, each <= 10 chars.
func userTags(raw string) []string {
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		t := strings.TrimSpace(part)
		if t == "" || utf8.RuneCountInString(t) > 10 {
			continue
		}
		dup := false
		for _, seen := range out {
			if seen == t {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, t)
		if len(out) >= 5 {
			break
		}
	}
	return out
}

func (a *api) list(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	page := c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	size := c.Int("page_size", 20)
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	active := c.String("is_active", "")
	var activePtr *int
	if active == "0" || active == "1" {
		v := 0
		if active == "1" {
			v = 1
		}
		activePtr = &v
	}
	rows, total, err := a.admin.ListAdminUsers(ctx, store.AdminUserFilter{
		Keyword:  strings.TrimSpace(c.String("keyword", "")),
		Role:     c.String("role", ""),
		IsActive: activePtr,
		Offset:   (page - 1) * size,
		Limit:    size,
	})
	if err != nil {
		return internal(c, err)
	}

	cfg, err := lotteryhandler.LoadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	now := time.Now()
	dayStart, dayEnd := lotteryhandler.DayWindowOf(cfg, now)
	weekStart, weekEnd := lotteryhandler.WeekWindowOf(cfg, now)

	list := make([]adminUser, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		out := adminUser{publicUser: userPublic(&row.User), LotteryQuota: row.LotteryQuota}
		lu, err := a.lotto.GetLotteryUser(ctx, row.ID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return internal(c, err)
		}
		total, today, week := 0, 0, 0
		if lu != nil {
			total, today, week, err = a.lotto.LotteryCounts(ctx, row.ID,
				lotteryhandler.TS(dayStart), lotteryhandler.TS(dayEnd),
				lotteryhandler.TS(weekStart), lotteryhandler.TS(weekEnd))
			if err != nil {
				return internal(c, err)
			}
			out.LotteryLeft = lotteryhandler.LeftFor(cfg, lu, total, today, week)
		}
		out.LotteryDrawn = total
		list = append(list, out)
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": size})
	return nil
}

var qqEmailRe = regexp.MustCompile(`^(\d{5,12})@(qq\.com|vip\.qq\.com)$`)

func qqAvatarFromEmail(email string) string {
	m := qqEmailRe.FindStringSubmatch(strings.TrimSpace(email))
	if m == nil {
		return ""
	}
	return "https://q1.qlogo.cn/g?b=qq&nk=" + m[1] + "&s=640"
}

func (a *api) save(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	self := c.User
	id := int64(c.Int("id", 0))
	username := strings.TrimSpace(c.String("username", ""))
	password := c.String("password", "")
	nickname := strings.TrimSpace(c.String("nickname", ""))
	email := strings.TrimSpace(c.String("email", ""))
	bio := strings.TrimSpace(c.String("bio", ""))
	role := "user"
	if c.String("role", "user") == "admin" {
		role = "admin"
	}
	active := 0
	if c.Int("is_active", 1) != 0 {
		active = 1
	}

	if username != "" && !auth.ValidUsername(username) {
		return httpapi.BadRequest("用户名只能包含字母数字下划线(3-20位)")
	}
	if email != "" && !auth.ValidEmail(email) {
		return httpapi.BadRequest("邮箱格式不正确")
	}
	if nickname == "" && username != "" {
		nickname = username
	}
	if utf8.RuneCountInString(nickname) > 20 {
		return httpapi.BadRequest("昵称不能超过 20 个字")
	}
	if utf8.RuneCountInString(bio) > 100 {
		return httpapi.BadRequest("简介不能超过 100 个字")
	}
	if username != "" {
		taken, err := a.admin.UsernameTaken(ctx, username, id)
		if err != nil {
			return internal(c, err)
		}
		if taken {
			return httpapi.BadRequest("用户名已存在")
		}
	}
	if email != "" {
		taken, err := a.admin.EmailTaken(ctx, email, id)
		if err != nil {
			return internal(c, err)
		}
		if taken {
			return httpapi.BadRequest("该邮箱已被注册")
		}
	}

	if id > 0 {
		old, err := a.store.FindUserByID(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			return httpapi.BadRequest("用户不存在")
		}
		if err != nil {
			return internal(c, err)
		}
		if self.ID == id && (role != "admin" || active == 0) {
			return httpapi.BadRequest("不能修改自己的角色, 也不能禁用自己的账号")
		}
		if username == "" {
			username = old.Username
		}
		if nickname == "" {
			nickname = old.Nickname
		}
		if email == "" {
			email = old.Email
		}
		if bio == "" {
			bio = old.Bio
		}
		if !c.Has("role") {
			role = old.Role
		}
		if !c.Has("is_active") {
			active = old.IsActive
		}
		if !auth.ValidUsername(username) {
			return httpapi.BadRequest("用户名只能包含字母数字下划线(3-20位)")
		}
		if password != "" && len(password) < 6 {
			return httpapi.BadRequest("密码至少 6 位")
		}
		u := store.AdminUserUpdate{
			Username: username, Nickname: nickname, Role: role, IsActive: active, Bio: bio,
			ResetEmailVerified: email != "" && email != old.Email,
		}
		if email != "" {
			u.Email = &email
		}
		if password != "" {
			hash, err := auth.HashPassword(password)
			if err != nil {
				return internal(c, err)
			}
			u.PasswordHash = hash
		}
		if strings.TrimSpace(old.Avatar) == "" {
			if qq := qqAvatarFromEmail(email); qq != "" {
				u.Avatar = &qq
			}
		}
		if err := a.admin.AdminUpdateUser(ctx, id, u); err != nil {
			return internal(c, err)
		}
		if active == 1 && old.IsActive == 0 {
			if err := a.store.PushNotification(ctx, id, "账号已恢复",
				"你的账号已由管理员解除封禁, 现在可以正常登录使用了。", "admin"); err != nil {
				c.Log.Warn("notify unban failed", "request_id", c.RequestID, "error", err)
			}
		}
	} else {
		if username == "" || !auth.ValidUsername(username) {
			return httpapi.BadRequest("用户名只能包含字母数字下划线(3-20位)")
		}
		if len(password) < 6 {
			return httpapi.BadRequest("密码至少 6 位")
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			return internal(c, err)
		}
		newID, err := a.store.CreateUser(ctx, store.NewUser{
			Username: username, PasswordHash: hash, Nickname: nickname,
			Email: email, EmailVerified: 0, Avatar: qqAvatarFromEmail(email),
			Role: role, IsActive: active, Bio: bio,
		})
		if err != nil {
			return internal(c, err)
		}
		id = newID
	}

	saved, err := a.store.FindUserByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("用户不存在")
	}
	if err != nil {
		return internal(c, err)
	}
	c.OK(userPublic(saved))
	return nil
}

func (a *api) delete(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	self := c.User
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if self.ID == id {
		return httpapi.BadRequest("不能删除自己的账号")
	}
	u, err := a.store.FindUserByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("用户不存在")
	}
	if err != nil {
		return internal(c, err)
	}
	if u.Role == "admin" {
		n, err := a.admin.CountActiveAdmins(ctx)
		if err != nil {
			return internal(c, err)
		}
		if n <= 1 {
			return httpapi.BadRequest("至少保留一个管理员")
		}
	}
	if err := a.admin.DeleteUser(ctx, id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
