// Package notificationhandler implements notifications, notification_read and
// notification_delete.
package notificationhandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store store.Store
	notif store.NotificationStore
}

func Register(r *httpapi.Registry, st store.Store) {
	ns, ok := st.(store.NotificationStore)
	if !ok {
		panic("store does not implement store.NotificationStore")
	}
	a := &api{store: st, notif: ns}
	r.Register("notifications", a.list)
	r.Register("notification_read", a.read)
	r.Register("notification_delete", a.delete)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

type notificationResp struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Type      string `json:"type"`
	Link      string `json:"link"`
	IsRead    int64  `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

func (a *api) list(c *httpapi.Ctx) error {
	page := c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := c.Int("page_size", 20)
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 50 {
		pageSize = 50
	}
	unreadOnly := c.Int("unread_only", 0) == 1
	rows, total, unread, byType, err := a.notif.ListNotifications(
		c.R.Context(), c.User.ID, unreadOnly, (page-1)*pageSize, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]notificationResp, 0, len(rows))
	for _, n := range rows {
		list = append(list, notificationResp{
			ID: n.ID, Title: n.Title, Content: n.Content, Type: n.Type,
			Link: n.Link, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
		})
	}
	c.OK(map[string]any{
		"list": list, "total": total, "unread": unread, "unread_by_type": byType,
		"page": page, "page_size": pageSize,
	})
	return nil
}

func (a *api) read(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	if c.Int("all", 0) == 1 {
		if err := a.notif.MarkNotificationsRead(ctx, c.User.ID, 0, true); err != nil {
			return internal(c, err)
		}
	} else {
		id := int64(c.Int("id", 0))
		if id <= 0 {
			return httpapi.BadRequest("参数错误")
		}
		if err := a.notif.MarkNotificationsRead(ctx, c.User.ID, id, false); err != nil {
			return internal(c, err)
		}
	}
	_, _, unread, _, err := a.notif.ListNotifications(ctx, c.User.ID, false, 0, 1)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true, "unread": unread})
	return nil
}

func (a *api) delete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if _, err := a.notif.DeleteNotification(c.R.Context(), c.User.ID, id); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true})
	return nil
}
