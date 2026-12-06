package store

import (
	"context"
	"sort"
	"strings"
)

var _ AdminUserStore = (*Memory)(nil)

func (m *Memory) ListAdminUsers(_ context.Context, f AdminUserFilter) ([]AdminUserRow, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(f.Keyword)
	matched := []*User{}
	for _, u := range m.users {
		if kw != "" {
			hay := strings.ToLower(u.Username + "\x00" + u.Nickname + "\x00" + u.Email + "\x00" + u.Tags)
			if !strings.Contains(hay, kw) {
				continue
			}
		}
		if f.Role != "" && u.Role != f.Role {
			continue
		}
		if f.IsActive != nil && u.IsActive != *f.IsActive {
			continue
		}
		matched = append(matched, u)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })
	total := len(matched)
	if f.Offset > 0 {
		if f.Offset >= len(matched) {
			matched = nil
		} else {
			matched = matched[f.Offset:]
		}
	}
	if f.Limit >= 0 && len(matched) > f.Limit {
		matched = matched[:f.Limit]
	}
	out := make([]AdminUserRow, 0, len(matched))
	for _, u := range matched {
		row := AdminUserRow{User: *u, LotteryQuota: -1}
		if lu, ok := m.lotteryUsers[u.ID]; ok {
			row.LotteryQuota = lu.Quota
		}
		out = append(out, row)
	}
	return out, total, nil
}

func (m *Memory) UsernameTaken(_ context.Context, username string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == username && u.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) EmailTaken(_ context.Context, email string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if email == "" {
		return false, nil
	}
	for _, u := range m.users {
		if u.Email == email && u.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) AdminUpdateUser(_ context.Context, id int64, u AdminUserUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	user.Username = u.Username
	user.Nickname = u.Nickname
	if u.Email == nil {
		user.Email = ""
	} else {
		user.Email = *u.Email
	}
	user.Role = u.Role
	user.IsActive = u.IsActive
	user.Bio = u.Bio
	if u.PasswordHash != "" {
		user.PasswordHash = u.PasswordHash
	}
	if u.ResetEmailVerified {
		user.EmailVerified = 0
	}
	if u.Avatar != nil {
		user.Avatar = *u.Avatar
	}
	return nil
}

func (m *Memory) DeleteUser(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.users, id)
	for token, uid := range m.sessions {
		if uid == id {
			delete(m.sessions, token)
		}
	}
	delete(m.lotteryUsers, id)
	return nil
}

func (m *Memory) CountActiveAdmins(_ context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, u := range m.users {
		if u.Role == "admin" && u.IsActive == 1 {
			n++
		}
	}
	return n, nil
}
