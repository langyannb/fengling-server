package store

import (
	"context"
	"sort"
	"strconv"
)

var _ PMStore = (*Memory)(nil)

// AddPMMessage seeds a private message.
func (m *Memory) AddPMMessage(msg PMMessage) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if msg.ID == 0 {
		m.nextPM++
		msg.ID = m.nextPM
	} else if msg.ID > m.nextPM {
		m.nextPM = msg.ID
	}
	if msg.CreatedAt == "" {
		msg.CreatedAt = nowString()
	}
	m.pmMessages = append(m.pmMessages, msg)
	if conv, ok := m.convData[msg.ConvID]; ok {
		if msg.ID > conv.LastMessageID {
			conv.LastMessageID = msg.ID
			conv.LastAt = msg.CreatedAt
			m.convData[msg.ConvID] = conv
		}
	}
	return msg.ID
}

func pmKey(userID, convID int64) string {
	return strconv.FormatInt(userID, 10) + ":" + strconv.FormatInt(convID, 10)
}

func (m *Memory) ListConversations(_ context.Context, userID int64) ([]PMConversation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []PMConversation{}
	for _, c := range m.convData {
		if c.UserA != userID && c.UserB != userID {
			continue
		}
		otherID := c.UserA
		if c.UserA == userID {
			otherID = c.UserB
		}
		if u := m.users[otherID]; u != nil {
			c.Other = UserBrief{ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Tags: u.Tags}
		} else {
			c.Other = UserBrief{ID: otherID}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].LastMessageID != out[j].LastMessageID {
			return out[i].LastMessageID > out[j].LastMessageID
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

func (m *Memory) GetConversation(_ context.Context, id int64) (*PMConversation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.convData[id]; ok {
		return &c, nil
	}
	return nil, nil
}

func (m *Memory) EnsureConversation(_ context.Context, a, b int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a == b {
		return 0, nil
	}
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	if id, ok := m.convs[[2]int64{lo, hi}]; ok {
		return id, nil
	}
	m.nextConv++
	id := m.nextConv
	m.convs[[2]int64{lo, hi}] = id
	m.convData[id] = PMConversation{ID: id, UserA: lo, UserB: hi, CreatedAt: nowString()}
	return id, nil
}

func (m *Memory) PMUnreadMap(_ context.Context, userID int64) (map[int64]Unread, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]Unread{}
	for _, msg := range m.pmMessages {
		if msg.ToUser != userID || msg.IsRecalled != 0 {
			continue
		}
		if msg.ID <= m.pmReads[pmKey(userID, msg.ConvID)] {
			continue
		}
		u := out[msg.ConvID]
		u.Count++
		if u.FirstID == 0 || msg.ID < u.FirstID {
			u.FirstID = msg.ID
		}
		out[msg.ConvID] = u
	}
	return out, nil
}

func (m *Memory) PMessagesByIDs(_ context.Context, ids []int64) (map[int64]PMMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[int64]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := map[int64]PMMessage{}
	for _, msg := range m.pmMessages {
		if want[msg.ID] {
			out[msg.ID] = msg
		}
	}
	return out, nil
}

func (m *Memory) ListPMMessages(_ context.Context, q PMMessageQuery) ([]PMMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	limit := q.Limit
	if limit < 1 {
		limit = 30
	}
	all := []PMMessage{}
	for _, msg := range m.pmMessages {
		if msg.ConvID == q.ConvID {
			all = append(all, msg)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID < all[j].ID })

	switch {
	case q.AroundID > 0:
		out := []PMMessage{}
		for _, msg := range all {
			if msg.ID <= q.AroundID {
				out = append(out, msg)
			}
		}
		if len(out) > limit {
			out = out[len(out)-limit:]
		}
		return out, nil
	case q.BeforeID > 0:
		out := []PMMessage{}
		for _, msg := range all {
			if msg.ID < q.BeforeID {
				out = append(out, msg)
			}
		}
		if len(out) > limit {
			out = out[len(out)-limit:]
		}
		return out, nil
	case q.AfterID > 0:
		out := []PMMessage{}
		for _, msg := range all {
			if msg.ID > q.AfterID && len(out) < limit {
				out = append(out, msg)
			}
		}
		return out, nil
	default:
		out := all
		if len(out) > limit {
			out = out[len(out)-limit:]
		}
		return out, nil
	}
}

func (m *Memory) CountPMMessagesBefore(_ context.Context, convID, id int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, msg := range m.pmMessages {
		if msg.ConvID == convID && msg.ID < id {
			n++
		}
	}
	return n, nil
}

func (m *Memory) LatestPMMessageID(_ context.Context, convID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var max int64
	for _, msg := range m.pmMessages {
		if msg.ConvID == convID && msg.ID > max {
			max = msg.ID
		}
	}
	return max, nil
}

func (m *Memory) FindPMClientMessage(_ context.Context, userID int64, clientMsgID string) (*SentPM, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sent, ok := m.pmClientMsgs[clientKey(userID, clientMsgID)]
	if !ok {
		return nil, nil
	}
	for _, msg := range m.pmMessages {
		if msg.ID == sent.ID {
			sent.CreatedAt = msg.CreatedAt
			break
		}
	}
	return &sent, nil
}

func (m *Memory) SavePMClientMessage(_ context.Context, userID int64, clientMsgID string, sent SentPM) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := clientKey(userID, clientMsgID)
	if _, ok := m.pmClientMsgs[key]; !ok {
		m.pmClientMsgs[key] = sent
	}
	return nil
}

func (m *Memory) LastUserPMMessageAt(_ context.Context, userID int64) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var latest *PMMessage
	for i := range m.pmMessages {
		msg := &m.pmMessages[i]
		if msg.FromUser == userID && (latest == nil || msg.ID > latest.ID) {
			latest = msg
		}
	}
	if latest == nil {
		return "", false, nil
	}
	return latest.CreatedAt, true, nil
}

func (m *Memory) InsertPMMessage(_ context.Context, msg NewPMMessage) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextPM++
	m.pmMessages = append(m.pmMessages, PMMessage{
		ID: m.nextPM, ConvID: msg.ConvID, FromUser: msg.FromUser, ToUser: msg.ToUser,
		Content: msg.Content, Image: msg.Image, ImageW: msg.ImageW, ImageH: msg.ImageH,
		Video: msg.Video, VideoW: msg.VideoW, VideoH: msg.VideoH,
		VideoDuration: msg.VideoDuration, VideoSize: msg.VideoSize, MsgType: msg.MsgType,
		CreatedAt: nowString(),
	})
	return m.nextPM, nil
}

func (m *Memory) UpdateConversationLast(_ context.Context, convID, messageID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.convData[convID]
	if !ok {
		return ErrNotFound
	}
	c.LastMessageID = messageID
	if len(m.pmMessages) > 0 {
		for i := len(m.pmMessages) - 1; i >= 0; i-- {
			if m.pmMessages[i].ID == messageID {
				c.LastAt = m.pmMessages[i].CreatedAt
				break
			}
		}
	}
	m.convData[convID] = c
	return nil
}

func (m *Memory) GetPMMessageMeta(_ context.Context, id int64) (*MessageMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, msg := range m.pmMessages {
		if msg.ID == id {
			return &MessageMeta{ID: msg.ID, ConvID: msg.ConvID, UserID: msg.FromUser, IsRecalled: msg.IsRecalled, CreatedAt: msg.CreatedAt}, nil
		}
	}
	return nil, nil
}

func (m *Memory) RecallPMMessage(_ context.Context, id, _ int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.pmMessages {
		if m.pmMessages[i].ID == id {
			m.pmMessages[i].IsRecalled = 1
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) SetPMRead(_ context.Context, userID, convID, lastID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := pmKey(userID, convID)
	if lastID > m.pmReads[key] {
		m.pmReads[key] = lastID
	}
	return m.pmReads[key], nil
}
