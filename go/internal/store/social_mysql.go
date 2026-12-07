package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ SocialStore = (*MySQL)(nil)

const groupColumns = "id, name, COALESCE(icon, ''), COALESCE(description, ''), COALESCE(notice, '')," +
	" COALESCE(sort_order, 0), COALESCE(is_active, 1), COALESCE(all_muted, 0), created_at"

func scanGroups(rows *sql.Rows) ([]Group, error) {
	out := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Icon, &g.Description, &g.Notice,
			&g.SortOrder, &g.IsActive, &g.AllMuted, &g.CreatedAt); err != nil {
			return nil, err
		}
		g.LastMessage = nil
		out = append(out, g)
	}
	return out, rows.Err()
}

func (m *MySQL) ListActiveGroups(ctx context.Context) ([]Group, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT "+groupColumns+" FROM social_groups WHERE is_active = 1 ORDER BY sort_order ASC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanGroups(rows)
}

func (m *MySQL) GetGroup(ctx context.Context, id int64) (*Group, error) {
	var g Group
	err := m.db.QueryRowContext(ctx, "SELECT "+groupColumns+" FROM social_groups WHERE id = ?", id).
		Scan(&g.ID, &g.Name, &g.Icon, &g.Description, &g.Notice, &g.SortOrder, &g.IsActive, &g.AllMuted, &g.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (m *MySQL) GroupAdmins(ctx context.Context, groupID int64) ([]GroupAdmin, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT DISTINCT u.id, u.nickname, u.username FROM social_messages m"+
			" INNER JOIN users u ON u.id = m.user_id WHERE m.group_id = ? AND u.role = 'admin'", groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GroupAdmin{}
	for rows.Next() {
		var (
			a        GroupAdmin
			nickname sql.NullString
		)
		if err := rows.Scan(&a.ID, &nickname, &a.Username); err != nil {
			return nil, err
		}
		if nickname.Valid {
			v := nickname.String
			a.Nickname = &v
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (m *MySQL) GroupCounts(ctx context.Context, groupIDs []int64) (map[int64]int64, map[int64]int64, error) {
	members := map[int64]int64{}
	messages := map[int64]int64{}
	if len(groupIDs) == 0 {
		return members, messages, nil
	}
	in := placeholders(len(groupIDs))
	args := int64Args(groupIDs)
	if err := m.countByGroup(ctx,
		"SELECT group_id, COUNT(*) FROM social_group_members WHERE group_id IN ("+in+") GROUP BY group_id",
		args, members); err != nil {
		return nil, nil, err
	}
	if err := m.countByGroup(ctx,
		"SELECT group_id, COUNT(*) FROM social_messages WHERE group_id IN ("+in+") AND is_recalled = 0 GROUP BY group_id",
		args, messages); err != nil {
		return nil, nil, err
	}
	return members, messages, nil
}

func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func (m *MySQL) countByGroup(ctx context.Context, q string, args []any, dst map[int64]int64) error {
	rows, err := m.db.QueryContext(ctx, q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			gid int64
			n   int64
		)
		if err := rows.Scan(&gid, &n); err != nil {
			return err
		}
		dst[gid] = n
	}
	return rows.Err()
}

func (m *MySQL) MemberGroupIDs(ctx context.Context, userID int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	if userID <= 0 {
		return out, nil
	}
	rows, err := m.db.QueryContext(ctx, "SELECT group_id FROM social_group_members WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var gid int64
		if err := rows.Scan(&gid); err != nil {
			return nil, err
		}
		out[gid] = true
	}
	return out, rows.Err()
}

func (m *MySQL) MutedGroupIDs(ctx context.Context, userID int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	if userID <= 0 {
		return out, nil
	}
	rows, err := m.db.QueryContext(ctx, "SELECT group_id FROM social_mutes WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var gid int64
		if err := rows.Scan(&gid); err != nil {
			return nil, err
		}
		out[gid] = true
	}
	return out, rows.Err()
}

func (m *MySQL) UnreadMap(ctx context.Context, userID int64) (map[int64]Unread, error) {
	out := map[int64]Unread{}
	if userID <= 0 {
		return out, nil
	}
	const q = `SELECT m.group_id, COUNT(*) AS c, MIN(m.id) AS first_id
	  FROM social_messages m
	  LEFT JOIN social_reads r ON r.group_id = m.group_id AND r.user_id = ?
	  WHERE m.is_recalled = 0 AND m.user_id <> ? AND m.id > COALESCE(r.last_read_id, 0)
	    AND (m.msg_type IS NULL OR m.msg_type <> 'system')
	  GROUP BY m.group_id`
	rows, err := m.db.QueryContext(ctx, q, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			gid int64
			u   Unread
		)
		if err := rows.Scan(&gid, &u.Count, &u.FirstID); err != nil {
			return nil, err
		}
		out[gid] = u
	}
	return out, rows.Err()
}

func (m *MySQL) MentionMap(ctx context.Context, userID int64) (map[int64]Mention, error) {
	out := map[int64]Mention{}
	if userID <= 0 {
		return out, nil
	}
	const q = `SELECT m.id, m.group_id, COALESCE(m.at_users, '')
	  FROM social_messages m
	  LEFT JOIN social_reads r ON r.group_id = m.group_id AND r.user_id = ?
	  WHERE m.is_recalled = 0 AND m.user_id <> ? AND COALESCE(m.at_users, '') <> ''
	    AND m.id > COALESCE(r.last_read_id, 0)
	  ORDER BY m.id ASC`
	rows, err := m.db.QueryContext(ctx, q, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id    int64
			gid   int64
			atRaw string
		)
		if err := rows.Scan(&id, &gid, &atRaw); err != nil {
			return nil, err
		}
		mt := out[gid]
		ids := parseIntList(atRaw)
		if containsInt(ids, 0) {
			mt.AtAll++
			if mt.AtAllFirst == 0 {
				mt.AtAllFirst = id
			}
		}
		if containsInt(ids, userID) {
			mt.AtMe++
			if mt.AtMeFirst == 0 {
				mt.AtMeFirst = id
			}
		}
		out[gid] = mt
	}
	return out, rows.Err()
}

func parseIntList(raw string) []int64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		n := parseInt64(strings.TrimSpace(p))
		out = append(out, n)
	}
	return out
}

func parseInt64(s string) int64 {
	var n int64
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int64(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

func containsInt(v []int64, want int64) bool {
	for _, n := range v {
		if n == want {
			return true
		}
	}
	return false
}

func (m *MySQL) LastMessages(ctx context.Context, groupIDs []int64) (map[int64]*LastMessage, error) {
	out := map[int64]*LastMessage{}
	if len(groupIDs) == 0 {
		return out, nil
	}
	q := `SELECT m.id, m.group_id, m.user_id, COALESCE(m.content, ''), COALESCE(m.image, ''),
	    COALESCE(m.msg_type, ''), COALESCE(m.video, ''), COALESCE(m.video_w, 0), COALESCE(m.video_h, 0),
	    COALESCE(m.video_duration, 0), m.created_at, COALESCE(u.nickname, ''), COALESCE(u.username, '')
	  FROM social_messages m LEFT JOIN users u ON u.id = m.user_id
	  WHERE m.is_recalled = 0
	    AND m.id = (SELECT MAX(x.id) FROM social_messages x WHERE x.group_id = m.group_id AND x.is_recalled = 0)
	    AND m.group_id IN (` + placeholders(len(groupIDs)) + `)`
	rows, err := m.db.QueryContext(ctx, q, int64Args(groupIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			lm  LastMessage
			gid int64
		)
		if err := rows.Scan(&lm.ID, &gid, &lm.UserID, &lm.Content, &lm.Image, &lm.MsgType,
			&lm.Video, &lm.VideoW, &lm.VideoH, &lm.VideoDuration, &lm.CreatedAt,
			&lm.Nickname, &lm.Username); err != nil {
			return nil, err
		}
		out[gid] = &lm
	}
	return out, rows.Err()
}

const messageColumns = `m.id, m.group_id, m.user_id, COALESCE(u.nickname, ''), COALESCE(u.username, ''),
	COALESCE(u.avatar, ''), COALESCE(u.role, 'user'), COALESCE(u.tags, ''),
	COALESCE(m.content, ''), COALESCE(m.image, ''), COALESCE(m.image_w, 0), COALESCE(m.image_h, 0),
	COALESCE(m.video, ''), COALESCE(m.video_w, 0), COALESCE(m.video_h, 0),
	COALESCE(m.video_duration, 0), COALESCE(m.video_size, 0),
	COALESCE(m.at_users, ''), COALESCE(m.quote_id, 0), COALESCE(m.msg_type, ''),
	COALESCE(m.is_recalled, 0), m.created_at`

const messageFrom = " FROM social_messages m LEFT JOIN users u ON u.id = m.user_id WHERE m.group_id = ?"

func scanMessages(rows *sql.Rows) ([]Message, error) {
	out := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.GroupID, &msg.UserID, &msg.Nickname, &msg.Username,
			&msg.Avatar, &msg.Role, &msg.Tags, &msg.Content, &msg.Image, &msg.ImageW, &msg.ImageH,
			&msg.Video, &msg.VideoW, &msg.VideoH, &msg.VideoDuration, &msg.VideoSize,
			&msg.AtUsers, &msg.QuoteID, &msg.MsgType, &msg.IsRecalled, &msg.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, msg)
	}
	return out, rows.Err()
}

func (m *MySQL) queryMessages(ctx context.Context, q string, args ...any) ([]Message, error) {
	rows, err := m.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (m *MySQL) ListMessages(ctx context.Context, q MessageQuery) ([]Message, error) {
	limit := q.Limit
	if limit < 1 {
		limit = 30
	}
	base := "SELECT " + messageColumns + messageFrom
	switch {
	case q.AroundID > 0:
		half := limit / 2
		if half < 5 {
			half = 5
		}
		before, err := m.queryMessages(ctx, base+" AND m.id <= ? ORDER BY m.id DESC LIMIT ?", q.GroupID, q.AroundID, half)
		if err != nil {
			return nil, err
		}
		after, err := m.queryMessages(ctx, base+" AND m.id > ? ORDER BY m.id ASC LIMIT ?", q.GroupID, q.AroundID, half)
		if err != nil {
			return nil, err
		}
		out := make([]Message, 0, len(before)+len(after))
		for i := len(before) - 1; i >= 0; i-- {
			out = append(out, before[i])
		}
		return append(out, after...), nil
	case q.BeforeID > 0:
		rows, err := m.queryMessages(ctx, base+" AND m.id < ? ORDER BY m.id DESC LIMIT ?", q.GroupID, q.BeforeID, limit)
		if err != nil {
			return nil, err
		}
		out := make([]Message, len(rows))
		for i := range rows {
			out[i] = rows[len(rows)-1-i]
		}
		return out, nil
	case q.AfterID > 0:
		return m.queryMessages(ctx, base+" AND m.id > ? ORDER BY m.id ASC LIMIT ?", q.GroupID, q.AfterID, limit)
	default:
		rows, err := m.queryMessages(ctx, base+" ORDER BY m.id DESC LIMIT ?", q.GroupID, limit)
		if err != nil {
			return nil, err
		}
		out := make([]Message, len(rows))
		for i := range rows {
			out[i] = rows[len(rows)-1-i]
		}
		return out, nil
	}
}

func (m *MySQL) CountMessagesBefore(ctx context.Context, groupID, id int64) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_messages WHERE group_id = ? AND id < ?", groupID, id).Scan(&n)
	return n, err
}

func (m *MySQL) QuoteMessages(ctx context.Context, ids []int64) (map[int64]Quote, error) {
	out := map[int64]Quote{}
	if len(ids) == 0 {
		return out, nil
	}
	q := `SELECT m.id, COALESCE(m.content, ''), m.user_id, COALESCE(u.nickname, '')
	  FROM social_messages m LEFT JOIN users u ON u.id = m.user_id
	  WHERE m.id IN (` + placeholders(len(ids)) + `)`
	rows, err := m.db.QueryContext(ctx, q, int64Args(ids)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id     int64
			text   string
			userID int64
			nick   string
		)
		if err := rows.Scan(&id, &text, &userID, &nick); err != nil {
			return nil, err
		}
		if nick == "" {
			nick = "用户" + int64String(userID)
		}
		out[id] = Quote{Nickname: nick, Content: text}
	}
	return out, rows.Err()
}

func int64String(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func (m *MySQL) GroupMemberIDs(ctx context.Context, groupID, excludeUserID int64) ([]int64, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT m.user_id FROM social_group_members m JOIN users u ON u.id = m.user_id"+
			" WHERE m.group_id = ? AND u.is_active = 1 AND m.user_id <> ?", groupID, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (m *MySQL) ListMembers(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]Member, int, error) {
	cond := " WHERE m.group_id = ?"
	args := []any{groupID}
	if keyword != "" {
		cond += " AND (u.nickname LIKE ? OR u.username LIKE ?)"
		like := "%" + keyword + "%"
		args = append(args, like, like)
	}
	var total int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_group_members m JOIN users u ON u.id = m.user_id"+cond,
		args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, offset)
	rows, err := m.db.QueryContext(ctx,
		"SELECT u.id, COALESCE(u.username, ''), COALESCE(u.nickname, ''), COALESCE(u.avatar, ''),"+
			" COALESCE(u.tags, ''), m.role, m.joined_at, COALESCE(u.role, 'user')"+
			" FROM social_group_members m JOIN users u ON u.id = m.user_id"+cond+
			" ORDER BY FIELD(m.role, 'owner', 'admin', 'member'), m.joined_at ASC, m.id ASC LIMIT ? OFFSET ?",
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var u Member
		if err := rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Tags,
			&u.GroupRole, &u.JoinedAt, &u.GlobalRole); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

func (m *MySQL) IsMember(ctx context.Context, groupID, userID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM social_group_members WHERE group_id = ? AND user_id = ? LIMIT 1", groupID, userID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) MutedUserIDs(ctx context.Context, groupID int64) (map[int64]bool, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT user_id FROM social_mutes WHERE group_id = ?", groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (m *MySQL) ListImages(ctx context.Context, groupID int64, offset, limit int) ([]GroupImage, int, error) {
	var total int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_messages WHERE group_id = ? AND is_recalled = 0 AND image <> ''",
		groupID).Scan(&total); err != nil {
		return nil, 0, err
	}
	const q = `SELECT m.id, m.user_id, COALESCE(u.nickname, ''), COALESCE(u.username, ''),
	    COALESCE(u.avatar, ''), COALESCE(m.image, ''), COALESCE(m.image_w, 0), COALESCE(m.image_h, 0),
	    m.created_at
	  FROM social_messages m LEFT JOIN users u ON u.id = m.user_id
	  WHERE m.group_id = ? AND m.is_recalled = 0 AND m.image <> ''
	  ORDER BY m.id DESC LIMIT ? OFFSET ?`
	rows, err := m.db.QueryContext(ctx, q, groupID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []GroupImage{}
	for rows.Next() {
		var img GroupImage
		if err := rows.Scan(&img.ID, &img.UserID, &img.Nickname, &img.Username, &img.Avatar,
			&img.Image, &img.ImageW, &img.ImageH, &img.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, img)
	}
	return out, total, rows.Err()
}

func (m *MySQL) LatestMessageID(ctx context.Context, groupID int64) (int64, error) {
	var id int64
	err := m.db.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(id), 0) FROM social_messages WHERE group_id = ?", groupID).Scan(&id)
	return id, err
}

func (m *MySQL) SetRead(ctx context.Context, userID, groupID, lastID int64) (int64, error) {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO social_reads (user_id, group_id, last_read_id, updated_at) VALUES (?, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE last_read_id = GREATEST(last_read_id, VALUES(last_read_id)), updated_at = NOW()`,
		userID, groupID, lastID)
	if err != nil {
		return 0, err
	}
	var stored int64
	err = m.db.QueryRowContext(ctx,
		"SELECT last_read_id FROM social_reads WHERE user_id = ? AND group_id = ?", userID, groupID).Scan(&stored)
	return stored, err
}

func (m *MySQL) FindClientMessage(ctx context.Context, userID int64, clientMsgID string) (*SentMessage, error) {
	const q = `SELECT c.msg_id, c.group_id, m.created_at, COALESCE(m.at_users, ''), COALESCE(m.quote_id, 0)
	  FROM ws_client_msgs c JOIN social_messages m ON m.id = c.msg_id
	  WHERE c.user_id = ? AND c.client_msg_id = ? AND c.group_id > 0
	  LIMIT 1`
	var (
		sent  SentMessage
		atRaw string
	)
	err := m.db.QueryRowContext(ctx, q, userID, clientMsgID).
		Scan(&sent.ID, &sent.GroupID, &sent.CreatedAt, &atRaw, &sent.QuoteID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if containsInt(parseIntList(atRaw), 0) {
		sent.AtAll = 1
	}
	return &sent, nil
}

func (m *MySQL) SaveClientMessage(ctx context.Context, userID int64, clientMsgID string, msg SentMessage) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT IGNORE INTO ws_client_msgs (user_id, client_msg_id, msg_id, conv_id, group_id) VALUES (?, ?, ?, 0, ?)",
		userID, clientMsgID, msg.ID, msg.GroupID)
	return err
}

func (m *MySQL) LastUserMessageAt(ctx context.Context, userID, groupID int64) (string, bool, error) {
	var created string
	err := m.db.QueryRowContext(ctx,
		"SELECT created_at FROM social_messages WHERE user_id = ? AND group_id = ? ORDER BY id DESC LIMIT 1",
		userID, groupID).Scan(&created)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return created, true, nil
}

func (m *MySQL) QuoteExists(ctx context.Context, messageID, groupID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM social_messages WHERE id = ? AND group_id = ? LIMIT 1", messageID, groupID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) InsertGroupMessage(ctx context.Context, msg NewMessage) (int64, error) {
	const q = `INSERT INTO social_messages
	  (group_id, user_id, content, image, image_w, image_h, video, video_w, video_h, video_duration,
	   video_size, at_users, quote_id, msg_type, is_recalled)
	  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`
	res, err := m.db.ExecContext(ctx, q,
		msg.GroupID, msg.UserID, msg.Content, msg.Image, msg.ImageW, msg.ImageH,
		msg.Video, msg.VideoW, msg.VideoH, msg.VideoDuration, msg.VideoSize,
		msg.AtUsers, msg.QuoteID, msg.MsgType)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) InsertSystemMessage(ctx context.Context, groupID, userID int64, content string) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO social_messages (group_id, user_id, content, image, image_w, image_h, at_users,
		   quote_id, is_recalled, msg_type) VALUES (?, ?, ?, '', 0, 0, NULL, 0, 0, 'system')`,
		groupID, userID, content)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) GetMessageMeta(ctx context.Context, id int64) (*MessageMeta, error) {
	var meta MessageMeta
	err := m.db.QueryRowContext(ctx,
		"SELECT id, group_id, user_id, COALESCE(is_recalled, 0), created_at FROM social_messages WHERE id = ?", id).
		Scan(&meta.ID, &meta.GroupID, &meta.UserID, &meta.IsRecalled, &meta.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

func (m *MySQL) RecallMessage(ctx context.Context, id, by int64) error {
	_, err := m.db.ExecContext(ctx,
		"UPDATE social_messages SET is_recalled = 1, recalled_by = ?, recalled_at = NOW() WHERE id = ?", by, id)
	return err
}

func (m *MySQL) JoinGroup(ctx context.Context, groupID, userID int64, role string) (bool, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT IGNORE INTO social_group_members (group_id, user_id, role, joined_at) VALUES (?, ?, ?, NOW())",
		groupID, userID, role)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (m *MySQL) LeaveGroup(ctx context.Context, groupID, userID int64) (bool, error) {
	res, err := m.db.ExecContext(ctx,
		"DELETE FROM social_group_members WHERE group_id = ? AND user_id = ?", groupID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (m *MySQL) SetAllMuted(ctx context.Context, groupID, muted int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE social_groups SET all_muted = ? WHERE id = ?", muted, groupID)
	return err
}

func (m *MySQL) SetGroupNotice(ctx context.Context, groupID int64, notice string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE social_groups SET notice = ? WHERE id = ?", notice, groupID)
	return err
}

func (m *MySQL) SetGroupMute(ctx context.Context, groupID, userID int64, muted bool) error {
	if muted {
		_, err := m.db.ExecContext(ctx,
			"INSERT IGNORE INTO social_mutes (group_id, user_id, created_at) VALUES (?, ?, NOW())", groupID, userID)
		return err
	}
	_, err := m.db.ExecContext(ctx, "DELETE FROM social_mutes WHERE group_id = ? AND user_id = ?", groupID, userID)
	return err
}

func (m *MySQL) UpsertUserMute(ctx context.Context, in UserMuteInput) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO social_user_mutes (group_id, user_id, until_at, reason, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE until_at = VALUES(until_at), reason = VALUES(reason),
		   created_by = VALUES(created_by), created_at = NOW()`,
		in.GroupID, in.UserID, in.UntilAt, in.Reason, in.CreatedBy)
	return err
}

func (m *MySQL) DeleteUserMute(ctx context.Context, userID, groupID int64) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"DELETE FROM social_user_mutes WHERE user_id = ? AND group_id = ?", userID, groupID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (m *MySQL) MergeNotification(ctx context.Context, userID int64, title, content, typ, link string) error {
	var id int64
	err := m.db.QueryRowContext(ctx,
		"SELECT id FROM notifications WHERE user_id = ? AND type = ? AND title = ? AND is_read = 0 ORDER BY id DESC LIMIT 1",
		userID, typ, title).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if id > 0 {
		_, err = m.db.ExecContext(ctx,
			"UPDATE notifications SET content = ?, link = ?, created_at = NOW() WHERE id = ?", content, link, id)
		return err
	}
	_, err = m.db.ExecContext(ctx,
		"INSERT INTO notifications (user_id, title, content, type, link, is_read) VALUES (?, ?, ?, ?, ?, 0)",
		userID, title, content, typ, link)
	return err
}

func (m *MySQL) PushNotificationLink(ctx context.Context, userID int64, title, content, typ, link string) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT INTO notifications (user_id, title, content, type, link, is_read) VALUES (?, ?, ?, ?, ?, 0)",
		userID, title, content, typ, link)
	return err
}
