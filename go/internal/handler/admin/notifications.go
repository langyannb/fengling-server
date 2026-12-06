package adminhandler

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) notifySend(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	title := strings.TrimSpace(strParam(c, "title", ""))
	content := strings.TrimSpace(strParam(c, "content", ""))
	if title == "" {
		return httpapi.BadRequest("标题不能为空")
	}
	if content == "" {
		return httpapi.BadRequest("内容不能为空")
	}
	if utf8.RuneCountInString(title) > 50 {
		return httpapi.BadRequest("标题不能超过 50 个字")
	}
	typ := "admin"
	if strings.TrimSpace(strParam(c, "type", "admin")) == "system" {
		typ = "system"
	}
	link := strings.TrimSpace(strParam(c, "link", ""))
	target := strings.TrimSpace(strParam(c, "target", "all"))

	count := 0
	if target == "" || target == "all" {
		target = "0"
	}
	uid, err := strconv.ParseInt(target, 10, 64)
	if err != nil {
		uid = 0
	}
	if uid == 0 {
		ids, err := a.admin.ActiveUserIDs(ctx)
		if err != nil {
			return internal(c, err)
		}
		for _, id := range ids {
			if err := a.social.PushNotificationLink(ctx, id, title, content, typ, link); err != nil {
				c.Log.Warn("notify send", "request_id", c.RequestID, "user_id", id, "error", err)
				continue
			}
			count++
		}
	} else {
		u, err := a.store.FindUserByID(ctx, uid)
		if err != nil || u == nil {
			return httpapi.BadRequest("用户不存在")
		}
		if err := a.social.PushNotificationLink(ctx, uid, title, content, typ, link); err != nil {
			return internal(c, err)
		}
		count = 1
	}
	c.OK(map[string]any{"ok": true, "count": count})
	return nil
}

type adminNotificationResp struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	Title     string  `json:"title"`
	Content   string  `json:"content"`
	Type      string  `json:"type"`
	Link      string  `json:"link"`
	IsRead    int64   `json:"is_read"`
	CreatedAt string  `json:"created_at"`
	Nickname  *string `json:"nickname"`
	Username  *string `json:"username"`
	UserName  string  `json:"user_name"`
}

func (a *api) notificationList(c *httpapi.Ctx) error {
	page, pageSize, offset := paged(c, 100, 20)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	rows, total, err := a.admin.ListAdminNotifications(c.R.Context(), keyword, offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]adminNotificationResp, 0, len(rows))
	for _, n := range rows {
		list = append(list, adminNotificationResp{
			ID: n.ID, UserID: n.UserID, Title: n.Title, Content: n.Content,
			Type: n.Type, Link: n.Link, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
			Nickname: n.Nickname, Username: n.Username, UserName: n.UserName,
		})
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}

func (a *api) notificationDelete(c *httpapi.Ctx) error {
	// Deliberate B9 safety change: PHP treats id<=0 as "clear all notifications".
	// Keep the capability but require all=1 explicitly; id<=0 is a parameter error.
	if intParam(c, "all", 0) == 1 {
		if _, err := a.admin.ClearNotifications(c.R.Context()); err != nil {
			return internal(c, err)
		}
		c.OK(map[string]any{"ok": true, "cleared": true})
		return nil
	}
	id := intParam(c, "id", 0)
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if _, err := a.admin.DeleteNotificationByID(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true})
	return nil
}
