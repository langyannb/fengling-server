package store

import (
	"context"
	"time"
)

var _ ProfileStore = (*Memory)(nil)

// Seed helpers for account/user_profile tests.

func (m *Memory) AddSocialMessage(userID, groupID int64, recalled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, memoryMessage{userID: userID, groupID: groupID, recalled: recalled})
}

func (m *Memory) AddConversation(a, b, id int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a > b {
		a, b = b, a
	}
	if id == 0 {
		m.nextConv++
		id = m.nextConv
	} else if id > m.nextConv {
		m.nextConv = id
	}
	m.convs[[2]int64{a, b}] = id
	if _, ok := m.convData[id]; !ok {
		m.convData[id] = PMConversation{ID: id, UserA: a, UserB: b, CreatedAt: nowString()}
	}
}

func (m *Memory) AddUserMute(userID, groupID int64, untilAt *string, reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mutes = append(m.mutes, memoryMute{
		userID:    userID,
		MuteState: MuteState{GroupID: groupID, UntilAt: untilAt, Reason: reason},
	})
}

func (m *Memory) UpdateUserProfile(_ context.Context, id int64, nickname, bio, avatar *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	if nickname != nil {
		u.Nickname = *nickname
	}
	if bio != nil {
		u.Bio = *bio
	}
	if avatar != nil {
		u.Avatar = *avatar
	}
	return nil
}

func (m *Memory) UpdateUserPassword(_ context.Context, id int64, passwordHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = passwordHash
	return nil
}

func (m *Memory) EmailUsedByOther(_ context.Context, email string, userID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, u := range m.users {
		if id != userID && u.Email != "" && u.Email == email {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) UpdateUserEmail(_ context.Context, id int64, email string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.Email = email
	u.EmailVerified = 1
	return nil
}

func (m *Memory) SetAvatarIfEmpty(_ context.Context, id int64, avatar string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	if u.Avatar == "" {
		u.Avatar = avatar
	}
	return nil
}

func (m *Memory) CountUserMessages(_ context.Context, userID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, msg := range m.messages {
		if msg.userID == userID && !msg.recalled {
			n++
		}
	}
	return n, nil
}

func (m *Memory) CountSameGroups(_ context.Context, a, b int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	groupsA := map[int64]bool{}
	for _, msg := range m.messages {
		if msg.userID == a {
			groupsA[msg.groupID] = true
		}
	}
	seen := map[int64]bool{}
	for _, msg := range m.messages {
		if msg.userID == b && groupsA[msg.groupID] {
			seen[msg.groupID] = true
		}
	}
	return len(seen), nil
}

func (m *Memory) FindConversationID(_ context.Context, a, b int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a == b {
		return 0, nil
	}
	if a > b {
		a, b = b, a
	}
	return m.convs[[2]int64{a, b}], nil
}

func (m *Memory) UserMuteState(_ context.Context, userID, groupID int64) (*MuteState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	best := -1
	for i, mute := range m.mutes {
		if mute.userID != userID {
			continue
		}
		if mute.GroupID != groupID && mute.GroupID != 0 {
			continue
		}
		if best == -1 || mute.GroupID > m.mutes[best].GroupID {
			best = i
		}
	}
	if best == -1 {
		return nil, nil
	}
	mute := m.mutes[best]
	if mute.UntilAt != nil {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", *mute.UntilAt, time.Local)
		if err != nil || !t.After(time.Now()) {
			m.mutes = append(m.mutes[:best], m.mutes[best+1:]...)
			return nil, nil
		}
	}
	return &mute.MuteState, nil
}
