package store

import (
	"context"
	"database/sql"
	"errors"
)

var _ PMStore = (*MySQL)(nil)

func (m *MySQL) ListConversations(ctx context.Context, userID int64) ([]PMConversation, error) {
	const q = `SELECT c.id, c.user_a, c.user_b, COALESCE(c.last_message_id, 0), c.last_at, c.created_at,
	    ua.id, COALESCE(ua.username, ''), COALESCE(ua.nickname, ''), COALESCE(ua.avatar, ''), COALESCE(ua.tags, ''),
	    ub.id, COALESCE(ub.username, ''), COALESCE(ub.nickname, ''), COALESCE(ub.avatar, ''), COALESCE(ub.tags, '')
	  FROM social_pms c
	  INNER JOIN users ua ON ua.id = c.user_a
	  INNER JOIN users ub ON ub.id = c.user_b
	  WHERE c.user_a = ? OR c.user_b = ?
	  ORDER BY c.last_message_id DESC, c.id DESC LIMIT 200`
	rows, err := m.db.QueryContext(ctx, q, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PMConversation{}
	for rows.Next() {
		var (
			c      PMConversation
			lastAt sql.NullString
			a, b   UserBrief
		)
		if err := rows.Scan(&c.ID, &c.UserA, &c.UserB, &c.LastMessageID, &lastAt, &c.CreatedAt,
			&a.ID, &a.Username, &a.Nickname, &a.Avatar, &a.Tags,
			&b.ID, &b.Username, &b.Nickname, &b.Avatar, &b.Tags); err != nil {
			return nil, err
		}
		if lastAt.Valid {
			c.LastAt = lastAt.String
		}
		if c.UserA == userID {
			c.Other = b
		} else {
			c.Other = a
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (m *MySQL) GetConversation(ctx context.Context, id int64) (*PMConversation, error) {
	var (
		c      PMConversation
		lastAt sql.NullString
	)
	err := m.db.QueryRowContext(ctx,
		"SELECT id, user_a, user_b, COALESCE(last_message_id, 0), last_at, created_at FROM social_pms WHERE id = ?", id).
		Scan(&c.ID, &c.UserA, &c.UserB, &c.LastMessageID, &lastAt, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if lastAt.Valid {
		c.LastAt = lastAt.String
	}
	return &c, nil
}

func (m *MySQL) EnsureConversation(ctx context.Context, a, b int64) (int64, error) {
	if a == b {
		return 0, nil
	}
	if a > b {
		a, b = b, a
	}
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO social_pms (user_a, user_b, created_at) VALUES (?, ?, NOW())
		 ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`, a, b)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) PMUnreadMap(ctx context.Context, userID int64) (map[int64]Unread, error) {
	out := map[int64]Unread{}
	if userID <= 0 {
		return out, nil
	}
	const q = `SELECT m.conv_id, COUNT(*) AS c, MIN(m.id) AS first_id
	  FROM social_pm_messages m
	  LEFT JOIN social_pm_reads r ON r.conv_id = m.conv_id AND r.user_id = ?
	  WHERE m.to_user = ? AND m.is_recalled = 0 AND m.id > COALESCE(r.last_read_id, 0)
	  GROUP BY m.conv_id`
	rows, err := m.db.QueryContext(ctx, q, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid int64
			u   Unread
		)
		if err := rows.Scan(&cid, &u.Count, &u.FirstID); err != nil {
			return nil, err
		}
		out[cid] = u
	}
	return out, rows.Err()
}

const pmColumns = `id, conv_id, from_user, to_user, COALESCE(content, ''), COALESCE(image, ''),
	COALESCE(image_w, 0), COALESCE(image_h, 0), COALESCE(video, ''), COALESCE(video_w, 0),
	COALESCE(video_h, 0), COALESCE(video_duration, 0), COALESCE(video_size, 0),
	COALESCE(msg_type, ''), COALESCE(is_recalled, 0), created_at`

func scanPMMessages(rows *sql.Rows) ([]PMMessage, error) {
	out := []PMMessage{}
	for rows.Next() {
		var p PMMessage
		if err := rows.Scan(&p.ID, &p.ConvID, &p.FromUser, &p.ToUser, &p.Content, &p.Image,
			&p.ImageW, &p.ImageH, &p.Video, &p.VideoW, &p.VideoH, &p.VideoDuration,
			&p.VideoSize, &p.MsgType, &p.IsRecalled, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (m *MySQL) queryPMMessages(ctx context.Context, q string, args ...any) ([]PMMessage, error) {
	rows, err := m.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPMMessages(rows)
}

func (m *MySQL) ListPMMessages(ctx context.Context, q PMMessageQuery) ([]PMMessage, error) {
	limit := q.Limit
	if limit < 1 {
		limit = 30
	}
	base := "SELECT " + pmColumns + " FROM social_pm_messages WHERE conv_id = ?"
	if q.AroundID > 0 {
		rows, err := m.queryPMMessages(ctx, base+" AND id <= ? ORDER BY id DESC LIMIT ?", q.ConvID, q.AroundID, limit)
		if err != nil {
			return nil, err
		}
		out := make([]PMMessage, len(rows))
		for i := range rows {
			out[i] = rows[len(rows)-1-i]
		}
		return out, nil
	}
	if q.BeforeID > 0 {
		rows, err := m.queryPMMessages(ctx, base+" AND id < ? ORDER BY id DESC LIMIT ?", q.ConvID, q.BeforeID, limit)
		if err != nil {
			return nil, err
		}
		out := make([]PMMessage, len(rows))
		for i := range rows {
			out[i] = rows[len(rows)-1-i]
		}
		return out, nil
	}
	if q.AfterID > 0 {
		return m.queryPMMessages(ctx, base+" AND id > ? ORDER BY id ASC LIMIT ?", q.ConvID, q.AfterID, limit)
	}
	rows, err := m.queryPMMessages(ctx, base+" ORDER BY id DESC LIMIT ?", q.ConvID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]PMMessage, len(rows))
	for i := range rows {
		out[i] = rows[len(rows)-1-i]
	}
	return out, nil
}

func (m *MySQL) CountPMMessagesBefore(ctx context.Context, convID, id int64) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_pm_messages WHERE conv_id = ? AND id < ?", convID, id).Scan(&n)
	return n, err
}

func (m *MySQL) PMessagesByIDs(ctx context.Context, ids []int64) (map[int64]PMMessage, error) {
	out := map[int64]PMMessage{}
	if len(ids) == 0 {
		return out, nil
	}
	q := "SELECT " + pmColumns + " FROM social_pm_messages WHERE id IN (" + placeholders(len(ids)) + ")"
	rows, err := m.db.QueryContext(ctx, q, int64Args(ids)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list, err := scanPMMessages(rows)
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		out[p.ID] = p
	}
	return out, nil
}

func (m *MySQL) LatestPMMessageID(ctx context.Context, convID int64) (int64, error) {
	var id int64
	err := m.db.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(id), 0) FROM social_pm_messages WHERE conv_id = ?", convID).Scan(&id)
	return id, err
}

func (m *MySQL) SetPMRead(ctx context.Context, userID, convID, lastID int64) (int64, error) {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO social_pm_reads (user_id, conv_id, last_read_id, updated_at) VALUES (?, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE last_read_id = GREATEST(last_read_id, VALUES(last_read_id)), updated_at = NOW()`,
		userID, convID, lastID)
	if err != nil {
		return 0, err
	}
	var stored int64
	err = m.db.QueryRowContext(ctx,
		"SELECT last_read_id FROM social_pm_reads WHERE user_id = ? AND conv_id = ?", userID, convID).Scan(&stored)
	return stored, err
}

func (m *MySQL) FindPMClientMessage(ctx context.Context, userID int64, clientMsgID string) (*SentPM, error) {
	const q = `SELECT c.msg_id, c.conv_id, m.created_at
	  FROM ws_client_msgs c JOIN social_pm_messages m ON m.id = c.msg_id
	  WHERE c.user_id = ? AND c.client_msg_id = ? AND c.conv_id > 0 AND c.group_id = 0
	  LIMIT 1`
	var sent SentPM
	err := m.db.QueryRowContext(ctx, q, userID, clientMsgID).Scan(&sent.ID, &sent.ConvID, &sent.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sent, nil
}

func (m *MySQL) SavePMClientMessage(ctx context.Context, userID int64, clientMsgID string, sent SentPM) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT IGNORE INTO ws_client_msgs (user_id, client_msg_id, msg_id, conv_id, group_id) VALUES (?, ?, ?, ?, 0)",
		userID, clientMsgID, sent.ID, sent.ConvID)
	return err
}

func (m *MySQL) LastUserPMMessageAt(ctx context.Context, userID int64) (string, bool, error) {
	var created string
	err := m.db.QueryRowContext(ctx,
		"SELECT created_at FROM social_pm_messages WHERE from_user = ? ORDER BY id DESC LIMIT 1", userID).
		Scan(&created)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return created, true, nil
}

func (m *MySQL) InsertPMMessage(ctx context.Context, msg NewPMMessage) (int64, error) {
	const q = `INSERT INTO social_pm_messages
	  (conv_id, from_user, to_user, content, image, image_w, image_h, video, video_w, video_h,
	   video_duration, video_size, msg_type, is_recalled)
	  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`
	res, err := m.db.ExecContext(ctx, q,
		msg.ConvID, msg.FromUser, msg.ToUser, msg.Content, msg.Image, msg.ImageW, msg.ImageH,
		msg.Video, msg.VideoW, msg.VideoH, msg.VideoDuration, msg.VideoSize, msg.MsgType)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateConversationLast(ctx context.Context, convID, messageID int64) error {
	_, err := m.db.ExecContext(ctx,
		"UPDATE social_pms SET last_message_id = ?, last_at = NOW() WHERE id = ?", messageID, convID)
	return err
}

func (m *MySQL) GetPMMessageMeta(ctx context.Context, id int64) (*MessageMeta, error) {
	var meta MessageMeta
	err := m.db.QueryRowContext(ctx,
		"SELECT id, conv_id, from_user, COALESCE(is_recalled, 0), created_at FROM social_pm_messages WHERE id = ?", id).
		Scan(&meta.ID, &meta.ConvID, &meta.UserID, &meta.IsRecalled, &meta.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

func (m *MySQL) RecallPMMessage(ctx context.Context, id, by int64) error {
	_, err := m.db.ExecContext(ctx,
		"UPDATE social_pm_messages SET is_recalled = 1, recalled_by = ?, recalled_at = NOW() WHERE id = ?", by, id)
	return err
}
