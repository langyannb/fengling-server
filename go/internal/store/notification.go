package store

import "context"

// NotificationStore is the notification list/read/delete contract.
type NotificationStore interface {
	ListNotifications(ctx context.Context, userID int64, unreadOnly bool, offset, limit int) (
		rows []Notification, total, unread int, byType map[string]int, err error)
	MarkNotificationsRead(ctx context.Context, userID, id int64, all bool) error
	DeleteNotification(ctx context.Context, userID, id int64) (bool, error)
}
