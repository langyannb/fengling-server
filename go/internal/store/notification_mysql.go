package store

import "context"

var _ NotificationStore = (*MySQL)(nil)

func (m *MySQL) ListNotifications(ctx context.Context, userID int64, unreadOnly bool, offset, limit int) ([]Notification, int, int, map[string]int, error) {
	cond := "user_id = ?"
	if unreadOnly {
		cond += " AND is_read = 0"
	}
	var total, unread int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM notifications WHERE "+cond, userID).Scan(&total); err != nil {
		return nil, 0, 0, nil, err
	}
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0", userID).Scan(&unread); err != nil {
		return nil, 0, 0, nil, err
	}
	byType := map[string]int{}
	rows, err := m.db.QueryContext(ctx,
		"SELECT type, COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0 GROUP BY type", userID)
	if err != nil {
		return nil, 0, 0, nil, err
	}
	for rows.Next() {
		var (
			typ string
			n   int
		)
		if err := rows.Scan(&typ, &n); err != nil {
			rows.Close()
			return nil, 0, 0, nil, err
		}
		byType[typ] = n
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, 0, nil, err
	}
	rows.Close()

	list, err := m.db.QueryContext(ctx,
		"SELECT id, user_id, COALESCE(title, ''), COALESCE(content, ''), COALESCE(type, ''), COALESCE(link, ''), is_read, created_at"+
			" FROM notifications WHERE "+cond+" ORDER BY id DESC LIMIT ? OFFSET ?",
		userID, limit, offset)
	if err != nil {
		return nil, 0, 0, nil, err
	}
	defer list.Close()
	out := []Notification{}
	for list.Next() {
		var n Notification
		if err := list.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.Type, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, 0, nil, err
		}
		out = append(out, n)
	}
	return out, total, unread, byType, list.Err()
}

func (m *MySQL) MarkNotificationsRead(ctx context.Context, userID, id int64, all bool) error {
	if all {
		_, err := m.db.ExecContext(ctx, "UPDATE notifications SET is_read = 1 WHERE user_id = ?", userID)
		return err
	}
	_, err := m.db.ExecContext(ctx, "UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (m *MySQL) DeleteNotification(ctx context.Context, userID, id int64) (bool, error) {
	res, err := m.db.ExecContext(ctx, "DELETE FROM notifications WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
