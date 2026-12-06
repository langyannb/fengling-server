package store

import (
	"context"
	"sort"
	"strings"
)

var _ AdminStore = (*Memory)(nil)

func (m *Memory) ListAllGroups(_ context.Context) ([]Group, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Group, len(m.groups))
	copy(out, m.groups)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) AdminGroupCounts(_ context.Context, groupIDs []int64) (map[int64]int64, map[int64]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	members := map[int64]int64{}
	messages := map[int64]int64{}
	for _, gid := range groupIDs {
		for _, mem := range m.groupMembers {
			if mem.groupID == gid {
				members[gid]++
			}
		}
		for _, msg := range m.groupMessages {
			if msg.GroupID == gid {
				messages[gid]++
			}
		}
	}
	return members, messages, nil
}

func (m *Memory) GroupNameExists(_ context.Context, name string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, g := range m.groups {
		if g.Name == name && g.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CreateGroup(_ context.Context, g NewGroup) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextGroup++
	m.groups = append(m.groups, Group{
		ID: m.nextGroup, Name: g.Name, Icon: g.Icon, Description: g.Description,
		Notice: g.Notice, SortOrder: g.SortOrder, IsActive: g.IsActive,
		AllMuted: g.AllMuted, CreatedAt: nowString(),
	})
	return m.nextGroup, nil
}

func (m *Memory) UpdateGroup(_ context.Context, id int64, u AdminGroupUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.groups {
		if m.groups[i].ID != id {
			continue
		}
		if u.Name != nil {
			m.groups[i].Name = *u.Name
		}
		if u.Icon != nil {
			m.groups[i].Icon = *u.Icon
		}
		if u.Description != nil {
			m.groups[i].Description = *u.Description
		}
		if u.Notice != nil {
			m.groups[i].Notice = *u.Notice
		}
		if u.SortOrder != nil {
			m.groups[i].SortOrder = *u.SortOrder
		}
		if u.IsActive != nil {
			m.groups[i].IsActive = *u.IsActive
		}
		if u.AllMuted != nil {
			m.groups[i].AllMuted = *u.AllMuted
		}
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteGroup(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.groupMessages[:0]
	for _, msg := range m.groupMessages {
		if msg.GroupID != id {
			kept = append(kept, msg)
		}
	}
	m.groupMessages = kept
	for i, g := range m.groups {
		if g.ID == id {
			m.groups = append(m.groups[:i], m.groups[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *Memory) ListAdminMessages(_ context.Context, groupID int64, keyword string, offset, limit int) ([]Message, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	all := []Message{}
	for _, msg := range m.groupMessages {
		if groupID > 0 && msg.GroupID != groupID {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(msg.Content), kw) {
			continue
		}
		m.enrichMessage(&msg)
		for _, g := range m.groups {
			if g.ID == msg.GroupID {
				msg.GroupName = g.Name
				break
			}
		}
		all = append(all, msg)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *Memory) DeleteSocialMessage(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, msg := range m.groupMessages {
		if msg.ID == id {
			m.groupMessages = append(m.groupMessages[:i], m.groupMessages[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) ClearSocialMessages(_ context.Context, groupID *int64, keyword string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if groupID == nil && keyword == "" {
		return 0, nil
	}
	kw := strings.ToLower(keyword)
	kept := m.groupMessages[:0]
	n := 0
	for _, msg := range m.groupMessages {
		match := true
		if groupID != nil && msg.GroupID != *groupID {
			match = false
		}
		if kw != "" && !strings.Contains(strings.ToLower(msg.Content), kw) {
			match = false
		}
		if match {
			n++
			continue
		}
		kept = append(kept, msg)
	}
	m.groupMessages = kept
	return n, nil
}

func (m *Memory) ActiveUserIDs(_ context.Context) ([]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []int64{}
	for id, u := range m.users {
		if u.IsActive == 1 {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func (m *Memory) ListAdminNotifications(_ context.Context, keyword string, offset, limit int) ([]AdminNotification, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	all := []AdminNotification{}
	for _, n := range m.notifRows {
		if kw != "" && !strings.Contains(strings.ToLower(n.Title), kw) &&
			!strings.Contains(strings.ToLower(n.Content), kw) {
			continue
		}
		an := AdminNotification{
			ID: n.ID, UserID: n.UserID, Title: n.Title, Content: n.Content,
			Type: n.Type, Link: n.Link, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
		}
		if u := m.users[n.UserID]; u != nil {
			if u.Nickname != "" {
				v := u.Nickname
				an.Nickname = &v
			}
			v := u.Username
			an.Username = &v
			an.UserName = u.Nickname
			if an.UserName == "" {
				an.UserName = u.Username
			}
		}
		all = append(all, an)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *Memory) DeleteNotificationByID(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, n := range m.notifRows {
		if n.ID == id {
			m.notifRows = append(m.notifRows[:i], m.notifRows[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) ClearNotifications(_ context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := len(m.notifRows)
	m.notifRows = nil
	return n, nil
}

func (m *Memory) AdminPMConversations(_ context.Context, keyword string, offset, limit int) ([]AdminPMConversation, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	all := []AdminPMConversation{}
	for _, c := range m.convData {
		a := m.users[c.UserA]
		b := m.users[c.UserB]
		if a == nil || b == nil {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(a.Nickname), kw) &&
			!strings.Contains(strings.ToLower(a.Username), kw) &&
			!strings.Contains(strings.ToLower(b.Nickname), kw) &&
			!strings.Contains(strings.ToLower(b.Username), kw) {
			continue
		}
		ac := AdminPMConversation{
			ID: c.ID, LastMessageID: c.LastMessageID, UserA: userBriefOf(a), UserB: userBriefOf(b),
			LastAt: c.LastAt, CreatedAt: c.CreatedAt,
		}
		var last *PMMessage
		for i := range m.pmMessages {
			msg := &m.pmMessages[i]
			if msg.ConvID == c.ID {
				ac.MessageCount++
				if last == nil || msg.ID > last.ID {
					last = msg
				}
			}
		}
		if last != nil {
			ac.LastContent, ac.LastImage = last.Content, last.Image
		}
		all = append(all, ac)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].LastMessageID != all[j].LastMessageID {
			return all[i].LastMessageID > all[j].LastMessageID
		}
		return all[i].ID > all[j].ID
	})
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func userBriefOf(u *User) UserBrief {
	return UserBrief{ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Tags: u.Tags}
}

func (m *Memory) AdminPMMessages(_ context.Context, convID int64, keyword string, offset, limit int) ([]AdminPMMessage, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	all := []AdminPMMessage{}
	for _, msg := range m.pmMessages {
		if msg.ConvID != convID {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(msg.Content), kw) {
			continue
		}
		item := AdminPMMessage{
			ID: msg.ID, ConvID: msg.ConvID, FromUser: msg.FromUser, ToUser: msg.ToUser,
			Content: msg.Content, Image: msg.Image, MsgType: msg.MsgType, Video: msg.Video,
			IsRecalled: msg.IsRecalled, CreatedAt: msg.CreatedAt,
		}
		if u := m.users[msg.FromUser]; u != nil {
			item.FromName = userDisplay(u)
		}
		if u := m.users[msg.ToUser]; u != nil {
			item.ToName = userDisplay(u)
		}
		all = append(all, item)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func userDisplay(u *User) string {
	if u.Nickname != "" {
		return u.Nickname
	}
	return u.Username
}

func (m *Memory) DeletePMMessage(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, msg := range m.pmMessages {
		if msg.ID != id {
			continue
		}
		m.pmMessages = append(m.pmMessages[:i], m.pmMessages[i+1:]...)
		c := m.convData[msg.ConvID]
		c.LastMessageID, c.LastAt = 0, ""
		for _, rest := range m.pmMessages {
			if rest.ConvID == msg.ConvID && rest.ID > c.LastMessageID {
				c.LastMessageID, c.LastAt = rest.ID, rest.CreatedAt
			}
		}
		m.convData[msg.ConvID] = c
		return true, nil
	}
	return false, nil
}

func (m *Memory) ClearPMConversation(_ context.Context, convID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	kept := m.pmMessages[:0]
	for _, msg := range m.pmMessages {
		if msg.ConvID == convID {
			n++
			continue
		}
		kept = append(kept, msg)
	}
	m.pmMessages = kept
	if c, ok := m.convData[convID]; ok {
		c.LastMessageID, c.LastAt = 0, ""
		m.convData[convID] = c
	}
	return n, nil
}

func (m *Memory) SetUserTags(_ context.Context, userID int64, tags string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[userID]; ok {
		u.Tags = tags
		return nil
	}
	return ErrNotFound
}

func (m *Memory) AllUserTags(_ context.Context) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []string{}
	for _, u := range m.users {
		if strings.TrimSpace(u.Tags) != "" {
			out = append(out, u.Tags)
		}
	}
	return out, nil
}

func (m *Memory) SetSettingValue(_ context.Context, key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[key] = value
	return nil
}
