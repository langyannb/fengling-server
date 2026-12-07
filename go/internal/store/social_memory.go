package store

import (
	"context"
	"sort"
	"strconv"
	"strings"
)

var _ SocialStore = (*Memory)(nil)

// Seed helpers for group-chat tests.

func (m *Memory) AddGroup(g Group) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g.ID == 0 {
		m.nextGroup++
		g.ID = m.nextGroup
	}
	if g.CreatedAt == "" {
		g.CreatedAt = nowString()
	}
	m.groups = append(m.groups, g)
	return g.ID
}

func (m *Memory) AddGroupMember(groupID, userID int64, role, joinedAt string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if joinedAt == "" {
		joinedAt = nowString()
	}
	m.nextGroupMember++
	m.groupMembers = append(m.groupMembers, memoryGroupMember{
		seq: m.nextGroupMember, groupID: groupID, userID: userID, role: role, joinedAt: joinedAt,
	})
}

func (m *Memory) AddGroupMessage(msg Message) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if msg.ID == 0 {
		m.nextGroupMsg++
		msg.ID = m.nextGroupMsg
	}
	if msg.CreatedAt == "" {
		msg.CreatedAt = nowString()
	}
	m.enrichMessage(&msg)
	m.groupMessages = append(m.groupMessages, msg)
	return msg.ID
}

func (m *Memory) enrichMessage(msg *Message) {
	u := m.users[msg.UserID]
	if u == nil {
		return
	}
	if msg.Nickname == "" {
		msg.Nickname = u.Nickname
	}
	if msg.Username == "" {
		msg.Username = u.Username
	}
	if msg.Avatar == "" {
		msg.Avatar = u.Avatar
	}
	if msg.Role == "" {
		msg.Role = u.Role
	}
	if msg.Tags == "" {
		msg.Tags = u.Tags
	}
}

func (m *Memory) AddGroupRead(userID, groupID, lastID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.groupReads[groupMemberKey(userID, groupID)] = lastID
}

func (m *Memory) AddGroupMute(groupID, userID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.groupMutes[groupMemberKey(groupID, userID)] = true
}

func groupMemberKey(a, b int64) string {
	return strconv.FormatInt(a, 10) + ":" + strconv.FormatInt(b, 10)
}

func (m *Memory) ListActiveGroups(_ context.Context) ([]Group, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Group{}
	for _, g := range m.groups {
		if g.IsActive == 1 {
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) GetGroup(_ context.Context, id int64) (*Group, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, g := range m.groups {
		if g.ID == id {
			c := g
			return &c, nil
		}
	}
	return nil, nil
}

func (m *Memory) GroupAdmins(_ context.Context, groupID int64) ([]GroupAdmin, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := map[int64]bool{}
	out := []GroupAdmin{}
	for _, msg := range m.groupMessages {
		if msg.GroupID != groupID || seen[msg.UserID] {
			continue
		}
		u := m.users[msg.UserID]
		if u == nil || u.Role != "admin" {
			continue
		}
		seen[u.ID] = true
		a := GroupAdmin{ID: u.ID, Username: u.Username}
		if u.Nickname != "" {
			v := u.Nickname
			a.Nickname = &v
		}
		out = append(out, a)
	}
	return out, nil
}

func (m *Memory) GroupCounts(_ context.Context, groupIDs []int64) (map[int64]int64, map[int64]int64, error) {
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
			if msg.GroupID == gid && msg.IsRecalled == 0 {
				messages[gid]++
			}
		}
	}
	return members, messages, nil
}

func (m *Memory) MemberGroupIDs(_ context.Context, userID int64) (map[int64]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]bool{}
	if userID <= 0 {
		return out, nil
	}
	for _, mem := range m.groupMembers {
		if mem.userID == userID {
			out[mem.groupID] = true
		}
	}
	return out, nil
}

func (m *Memory) MutedGroupIDs(_ context.Context, userID int64) (map[int64]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]bool{}
	for _, g := range m.groups {
		if m.groupMutes[groupMemberKey(g.ID, userID)] {
			out[g.ID] = true
		}
	}
	return out, nil
}

func (m *Memory) UnreadMap(_ context.Context, userID int64) (map[int64]Unread, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]Unread{}
	if userID <= 0 {
		return out, nil
	}
	for _, msg := range m.groupMessages {
		if msg.UserID == userID || msg.IsRecalled != 0 || msg.MsgType == "system" {
			continue
		}
		if msg.ID <= m.groupReads[groupMemberKey(userID, msg.GroupID)] {
			continue
		}
		u := out[msg.GroupID]
		u.Count++
		if u.FirstID == 0 || msg.ID < u.FirstID {
			u.FirstID = msg.ID
		}
		out[msg.GroupID] = u
	}
	return out, nil
}

func (m *Memory) MentionMap(_ context.Context, userID int64) (map[int64]Mention, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]Mention{}
	if userID <= 0 {
		return out, nil
	}
	for _, msg := range m.groupMessages {
		if msg.UserID == userID || msg.IsRecalled != 0 || strings.TrimSpace(msg.AtUsers) == "" {
			continue
		}
		if msg.ID <= m.groupReads[groupMemberKey(userID, msg.GroupID)] {
			continue
		}
		mt := out[msg.GroupID]
		ids := parseIntList(msg.AtUsers)
		if containsInt(ids, 0) {
			mt.AtAll++
			if mt.AtAllFirst == 0 {
				mt.AtAllFirst = msg.ID
			}
		}
		if containsInt(ids, userID) {
			mt.AtMe++
			if mt.AtMeFirst == 0 {
				mt.AtMeFirst = msg.ID
			}
		}
		out[msg.GroupID] = mt
	}
	return out, nil
}

func (m *Memory) LastMessages(_ context.Context, groupIDs []int64) (map[int64]*LastMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]*LastMessage{}
	for _, gid := range groupIDs {
		var latest *Message
		for i := range m.groupMessages {
			msg := &m.groupMessages[i]
			if msg.GroupID != gid || msg.IsRecalled != 0 {
				continue
			}
			if latest == nil || msg.ID > latest.ID {
				latest = msg
			}
		}
		if latest == nil {
			continue
		}
		out[gid] = &LastMessage{
			ID: latest.ID, UserID: latest.UserID, Nickname: latest.Nickname, Username: latest.Username,
			Content: latest.Content, Image: latest.Image, MsgType: latest.MsgType, Video: latest.Video,
			VideoW: latest.VideoW, VideoH: latest.VideoH, VideoDuration: latest.VideoDuration,
			CreatedAt: latest.CreatedAt,
		}
	}
	return out, nil
}

func (m *Memory) ListMessages(_ context.Context, q MessageQuery) ([]Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	limit := q.Limit
	if limit < 1 {
		limit = 30
	}
	all := []Message{}
	for _, msg := range m.groupMessages {
		if msg.GroupID == q.GroupID {
			all = append(all, msg)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID < all[j].ID })

	var out []Message
	switch {
	case q.AroundID > 0:
		half := limit / 2
		if half < 5 {
			half = 5
		}
		before := []Message{}
		for _, msg := range all {
			if msg.ID <= q.AroundID {
				before = append(before, msg)
			}
		}
		if len(before) > half {
			before = before[len(before)-half:]
		}
		after := []Message{}
		for _, msg := range all {
			if msg.ID > q.AroundID && len(after) < half {
				after = append(after, msg)
			}
		}
		out = append(before, after...)
	case q.BeforeID > 0:
		for _, msg := range all {
			if msg.ID < q.BeforeID {
				out = append(out, msg)
			}
		}
		if len(out) > limit {
			out = out[len(out)-limit:]
		}
	case q.AfterID > 0:
		for _, msg := range all {
			if msg.ID > q.AfterID && len(out) < limit {
				out = append(out, msg)
			}
		}
	default:
		out = all
		if len(out) > limit {
			out = out[len(out)-limit:]
		}
	}
	return out, nil
}

func (m *Memory) CountMessagesBefore(_ context.Context, groupID, id int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, msg := range m.groupMessages {
		if msg.GroupID == groupID && msg.ID < id {
			n++
		}
	}
	return n, nil
}

func (m *Memory) QuoteMessages(_ context.Context, ids []int64) (map[int64]Quote, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[int64]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := map[int64]Quote{}
	for _, msg := range m.groupMessages {
		if !want[msg.ID] {
			continue
		}
		nick := msg.Nickname
		if nick == "" {
			nick = "用户" + int64String(msg.UserID)
		}
		out[msg.ID] = Quote{Nickname: nick, Content: msg.Content}
	}
	return out, nil
}

func (m *Memory) GroupMemberIDs(_ context.Context, groupID, excludeUserID int64) ([]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []int64{}
	seen := map[int64]bool{}
	for _, mem := range m.groupMembers {
		if mem.groupID != groupID || mem.userID == excludeUserID || seen[mem.userID] {
			continue
		}
		u := m.users[mem.userID]
		if u == nil || u.IsActive != 1 {
			continue
		}
		seen[mem.userID] = true
		out = append(out, mem.userID)
	}
	return out, nil
}

func roleRank(role string) int {
	switch role {
	case "owner":
		return 0
	case "admin":
		return 1
	default:
		return 2
	}
}

func (m *Memory) ListMembers(_ context.Context, groupID int64, keyword string, offset, limit int) ([]Member, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	filtered := []memoryGroupMember{}
	for _, mem := range m.groupMembers {
		if mem.groupID != groupID {
			continue
		}
		u := m.users[mem.userID]
		if u == nil {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(u.Nickname), kw) &&
			!strings.Contains(strings.ToLower(u.Username), kw) {
			continue
		}
		filtered = append(filtered, mem)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		ri, rj := roleRank(filtered[i].role), roleRank(filtered[j].role)
		if ri != rj {
			return ri < rj
		}
		if filtered[i].joinedAt != filtered[j].joinedAt {
			return filtered[i].joinedAt < filtered[j].joinedAt
		}
		return filtered[i].seq < filtered[j].seq
	})
	total := len(filtered)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	out := []Member{}
	for _, mem := range filtered[offset:end] {
		u := m.users[mem.userID]
		out = append(out, Member{
			ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar,
			Tags: u.Tags, GroupRole: mem.role, JoinedAt: mem.joinedAt, GlobalRole: u.Role,
		})
	}
	return out, total, nil
}

func (m *Memory) IsMember(_ context.Context, groupID, userID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, mem := range m.groupMembers {
		if mem.groupID == groupID && mem.userID == userID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) MutedUserIDs(_ context.Context, groupID int64) (map[int64]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]bool{}
	for _, mem := range m.groupMembers {
		if mem.groupID == groupID && m.groupMutes[groupMemberKey(groupID, mem.userID)] {
			out[mem.userID] = true
		}
	}
	return out, nil
}

func (m *Memory) ListImages(_ context.Context, groupID int64, offset, limit int) ([]GroupImage, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := []GroupImage{}
	for _, msg := range m.groupMessages {
		if msg.GroupID != groupID || msg.IsRecalled != 0 || msg.Image == "" {
			continue
		}
		all = append(all, GroupImage{
			ID: msg.ID, UserID: msg.UserID, Nickname: msg.Nickname, Username: msg.Username,
			Avatar: msg.Avatar, Image: msg.Image, ImageW: msg.ImageW, ImageH: msg.ImageH,
			CreatedAt: msg.CreatedAt,
		})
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

func (m *Memory) LatestMessageID(_ context.Context, groupID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var max int64
	for _, msg := range m.groupMessages {
		if msg.GroupID == groupID && msg.ID > max {
			max = msg.ID
		}
	}
	return max, nil
}

func (m *Memory) SetRead(_ context.Context, userID, groupID, lastID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := groupMemberKey(userID, groupID)
	if lastID > m.groupReads[key] {
		m.groupReads[key] = lastID
	}
	return m.groupReads[key], nil
}

func clientKey(userID int64, clientMsgID string) string {
	return strconv.FormatInt(userID, 10) + ":" + clientMsgID
}

func (m *Memory) FindClientMessage(_ context.Context, userID int64, clientMsgID string) (*SentMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sent, ok := m.clientMsgs[clientKey(userID, clientMsgID)]
	if !ok {
		return nil, nil
	}
	for _, msg := range m.groupMessages {
		if msg.ID == sent.ID {
			sent.CreatedAt = msg.CreatedAt
			sent.AtAll = 0
			if containsInt(parseIntList(msg.AtUsers), 0) {
				sent.AtAll = 1
			}
			sent.QuoteID = msg.QuoteID
			break
		}
	}
	return &sent, nil
}

func (m *Memory) SaveClientMessage(_ context.Context, userID int64, clientMsgID string, msg SentMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := clientKey(userID, clientMsgID)
	if _, ok := m.clientMsgs[key]; !ok {
		m.clientMsgs[key] = msg
	}
	return nil
}

func (m *Memory) LastUserMessageAt(_ context.Context, userID, groupID int64) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var latest *Message
	for i := range m.groupMessages {
		msg := &m.groupMessages[i]
		if msg.UserID == userID && msg.GroupID == groupID && (latest == nil || msg.ID > latest.ID) {
			latest = msg
		}
	}
	if latest == nil {
		return "", false, nil
	}
	return latest.CreatedAt, true, nil
}

func (m *Memory) QuoteExists(_ context.Context, messageID, groupID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, msg := range m.groupMessages {
		if msg.ID == messageID && msg.GroupID == groupID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) InsertGroupMessage(_ context.Context, msg NewMessage) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextGroupMsg++
	stored := Message{
		ID: m.nextGroupMsg, GroupID: msg.GroupID, UserID: msg.UserID, Content: msg.Content,
		Image: msg.Image, ImageW: msg.ImageW, ImageH: msg.ImageH, Video: msg.Video,
		VideoW: msg.VideoW, VideoH: msg.VideoH, VideoDuration: msg.VideoDuration,
		VideoSize: msg.VideoSize, AtUsers: msg.AtUsers, QuoteID: msg.QuoteID,
		MsgType: msg.MsgType, CreatedAt: nowString(),
	}
	m.enrichMessage(&stored)
	m.groupMessages = append(m.groupMessages, stored)
	return m.nextGroupMsg, nil
}

func (m *Memory) InsertSystemMessage(_ context.Context, groupID, userID int64, content string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextGroupMsg++
	m.groupMessages = append(m.groupMessages, Message{
		ID: m.nextGroupMsg, GroupID: groupID, UserID: userID, Content: content,
		MsgType: "system", CreatedAt: nowString(),
	})
	return m.nextGroupMsg, nil
}

func (m *Memory) GetMessageMeta(_ context.Context, id int64) (*MessageMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, msg := range m.groupMessages {
		if msg.ID == id {
			return &MessageMeta{ID: msg.ID, GroupID: msg.GroupID, UserID: msg.UserID, IsRecalled: msg.IsRecalled, CreatedAt: msg.CreatedAt}, nil
		}
	}
	return nil, nil
}

func (m *Memory) RecallMessage(_ context.Context, id, _ int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.groupMessages {
		if m.groupMessages[i].ID == id {
			m.groupMessages[i].IsRecalled = 1
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) JoinGroup(_ context.Context, groupID, userID int64, role string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, mem := range m.groupMembers {
		if mem.groupID == groupID && mem.userID == userID {
			return false, nil
		}
	}
	m.nextGroupMember++
	m.groupMembers = append(m.groupMembers, memoryGroupMember{
		seq: m.nextGroupMember, groupID: groupID, userID: userID, role: role, joinedAt: nowString(),
	})
	return true, nil
}

func (m *Memory) LeaveGroup(_ context.Context, groupID, userID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, mem := range m.groupMembers {
		if mem.groupID == groupID && mem.userID == userID {
			m.groupMembers = append(m.groupMembers[:i], m.groupMembers[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) SetAllMuted(_ context.Context, groupID, muted int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.groups {
		if m.groups[i].ID == groupID {
			m.groups[i].AllMuted = muted
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) SetGroupNotice(_ context.Context, groupID int64, notice string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.groups {
		if m.groups[i].ID == groupID {
			m.groups[i].Notice = notice
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) SetGroupMute(_ context.Context, groupID, userID int64, muted bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if muted {
		m.groupMutes[groupMemberKey(groupID, userID)] = true
	} else {
		delete(m.groupMutes, groupMemberKey(groupID, userID))
	}
	return nil
}

func (m *Memory) UpsertUserMute(_ context.Context, in UserMuteInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.mutes {
		if m.mutes[i].userID == in.UserID && m.mutes[i].GroupID == in.GroupID {
			m.mutes[i].UntilAt = in.UntilAt
			m.mutes[i].Reason = in.Reason
			return nil
		}
	}
	m.mutes = append(m.mutes, memoryMute{
		userID:    in.UserID,
		MuteState: MuteState{GroupID: in.GroupID, UntilAt: in.UntilAt, Reason: in.Reason},
	})
	return nil
}

func (m *Memory) DeleteUserMute(_ context.Context, userID, groupID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := int64(0)
	kept := m.mutes[:0]
	for _, mute := range m.mutes {
		if mute.userID == userID && mute.GroupID == groupID {
			n++
			continue
		}
		kept = append(kept, mute)
	}
	m.mutes = kept
	return n, nil
}

func (m *Memory) MergeNotification(_ context.Context, userID int64, title, content, typ, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.notifRows {
		n := &m.notifRows[i]
		if n.UserID == userID && n.Type == typ && n.Title == title && n.IsRead == 0 {
			n.Content, n.Link = content, link
			return nil
		}
	}
	m.nextNotif++
	m.notifs++
	m.notifRows = append(m.notifRows, Notification{
		ID: m.nextNotif, UserID: userID, Title: title, Content: content,
		Type: typ, Link: link, CreatedAt: nowString(),
	})
	return nil
}

func (m *Memory) PushNotificationLink(_ context.Context, userID int64, title, content, typ, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextNotif++
	m.notifs++
	m.notifRows = append(m.notifRows, Notification{
		ID: m.nextNotif, UserID: userID, Title: title, Content: content,
		Type: typ, Link: link, CreatedAt: nowString(),
	})
	return nil
}

// GroupMessagesSnapshot returns stored group messages for assertions.
func (m *Memory) GroupMessagesSnapshot() []Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Message, len(m.groupMessages))
	copy(out, m.groupMessages)
	return out
}
