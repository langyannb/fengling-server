package store

import (
	"context"
	"sort"
)

var _ NotificationStore = (*Memory)(nil)

func (m *Memory) ListNotifications(_ context.Context, userID int64, unreadOnly bool, offset, limit int) ([]Notification, int, int, map[string]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := []Notification{}
	for _, n := range m.notifRows {
		if n.UserID == userID {
			all = append(all, n)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	unread := 0
	byType := map[string]int{}
	for _, n := range all {
		if n.IsRead == 0 {
			unread++
			byType[n.Type]++
		}
	}
	filtered := all
	if unreadOnly {
		filtered = []Notification{}
		for _, n := range all {
			if n.IsRead == 0 {
				filtered = append(filtered, n)
			}
		}
	}
	total := len(filtered)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return filtered[offset:end], total, unread, byType, nil
}

func (m *Memory) MarkNotificationsRead(_ context.Context, userID, id int64, all bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.notifRows {
		n := &m.notifRows[i]
		if n.UserID != userID {
			continue
		}
		if all || n.ID == id {
			n.IsRead = 1
		}
	}
	return nil
}

func (m *Memory) DeleteNotification(_ context.Context, userID, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, n := range m.notifRows {
		if n.ID == id && n.UserID == userID {
			m.notifRows = append(m.notifRows[:i], m.notifRows[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}
