package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ AdminStore = (*MySQL)(nil)

func (m *MySQL) ListAllGroups(ctx context.Context) ([]Group, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT "+groupColumns+" FROM social_groups ORDER BY sort_order ASC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanGroups(rows)
}

func (m *MySQL) AdminGroupCounts(ctx context.Context, groupIDs []int64) (map[int64]int64, map[int64]int64, error) {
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
		"SELECT group_id, COUNT(*) FROM social_messages WHERE group_id IN ("+in+") GROUP BY group_id",
		args, messages); err != nil {
		return nil, nil, err
	}
	return members, messages, nil
}

func (m *MySQL) GroupNameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM social_groups WHERE name = ? AND id <> ? LIMIT 1", name, excludeID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) CreateGroup(ctx context.Context, g NewGroup) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO social_groups (name, icon, description, sort_order, is_active, notice, all_muted)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		g.Name, g.Icon, g.Description, g.SortOrder, g.IsActive, g.Notice, g.AllMuted)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateGroup(ctx context.Context, id int64, u AdminGroupUpdate) error {
	var (
		sets []string
		args []any
	)
	add := func(col string, v any) {
		sets = append(sets, col+" = ?")
		args = append(args, v)
	}
	if u.Name != nil {
		add("name", *u.Name)
	}
	if u.Icon != nil {
		add("icon", *u.Icon)
	}
	if u.Description != nil {
		add("description", *u.Description)
	}
	if u.Notice != nil {
		add("notice", *u.Notice)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if u.IsActive != nil {
		add("is_active", *u.IsActive)
	}
	if u.AllMuted != nil {
		add("all_muted", *u.AllMuted)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE social_groups SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteGroup(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// No foreign keys in the baseline, so delete every row that names the
	// group. Leaving members/reads/mutes behind makes a re-created id inherit
	// another group's membership and unread state.
	for _, q := range []string{
		"DELETE FROM social_messages WHERE group_id = ?",
		"DELETE FROM social_group_members WHERE group_id = ?",
		"DELETE FROM social_mutes WHERE group_id = ?",
		"DELETE FROM social_reads WHERE group_id = ?",
		"DELETE FROM social_user_mutes WHERE group_id = ?",
		"DELETE FROM ws_client_msgs WHERE group_id = ?",
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM social_groups WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) ListAdminMessages(ctx context.Context, groupID int64, keyword string, offset, limit int) ([]Message, int, error) {
	where := []string{}
	args := []any{}
	if groupID > 0 {
		where = append(where, "m.group_id = ?")
		args = append(args, groupID)
	}
	if keyword != "" {
		where = append(where, "m.content LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_messages m"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := "SELECT " + messageColumns + ", COALESCE(g.name, '') FROM social_messages m" +
		" LEFT JOIN users u ON u.id = m.user_id LEFT JOIN social_groups g ON g.id = m.group_id" +
		cond + " ORDER BY m.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.GroupID, &msg.UserID, &msg.Nickname, &msg.Username,
			&msg.Avatar, &msg.Role, &msg.Tags, &msg.Content, &msg.Image, &msg.ImageW, &msg.ImageH,
			&msg.Video, &msg.VideoW, &msg.VideoH, &msg.VideoDuration, &msg.VideoSize,
			&msg.AtUsers, &msg.QuoteID, &msg.MsgType, &msg.IsRecalled, &msg.CreatedAt, &msg.GroupName); err != nil {
			return nil, 0, err
		}
		out = append(out, msg)
	}
	return out, total, rows.Err()
}

func (m *MySQL) DeleteSocialMessage(ctx context.Context, id int64) (bool, error) {
	res, err := m.db.ExecContext(ctx, "DELETE FROM social_messages WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (m *MySQL) ClearSocialMessages(ctx context.Context, groupID *int64, keyword string) (int, error) {
	where := []string{}
	args := []any{}
	if groupID != nil {
		where = append(where, "group_id = ?")
		args = append(args, *groupID)
	}
	if keyword != "" {
		where = append(where, "content LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	if len(where) == 0 {
		return 0, nil
	}
	res, err := m.db.ExecContext(ctx, "DELETE FROM social_messages WHERE "+strings.Join(where, " AND "), args...)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (m *MySQL) ActiveUserIDs(ctx context.Context) ([]int64, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT id FROM users WHERE is_active = 1")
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

func (m *MySQL) ListAdminNotifications(ctx context.Context, keyword string, offset, limit int) ([]AdminNotification, int, error) {
	cond := ""
	args := []any{}
	if keyword != "" {
		cond = " WHERE (n.title LIKE ? OR n.content LIKE ?)"
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM notifications n"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT n.id, n.user_id, COALESCE(n.title, ''), COALESCE(n.content, ''), COALESCE(n.type, ''),
	    COALESCE(n.link, ''), COALESCE(n.is_read, 0), n.created_at, u.nickname, u.username
	  FROM notifications n LEFT JOIN users u ON u.id = n.user_id` + cond +
		" ORDER BY n.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AdminNotification{}
	for rows.Next() {
		var (
			n        AdminNotification
			nickname sql.NullString
			username sql.NullString
		)
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.Type, &n.Link,
			&n.IsRead, &n.CreatedAt, &nickname, &username); err != nil {
			return nil, 0, err
		}
		if nickname.Valid {
			v := nickname.String
			n.Nickname = &v
		}
		if username.Valid {
			v := username.String
			n.Username = &v
		}
		n.UserName = displayUserName(nickname, username)
		out = append(out, n)
	}
	return out, total, rows.Err()
}

func displayUserName(nickname, username sql.NullString) string {
	if nickname.Valid && nickname.String != "" {
		return nickname.String
	}
	return username.String
}

func (m *MySQL) DeleteNotificationByID(ctx context.Context, id int64) (bool, error) {
	res, err := m.db.ExecContext(ctx, "DELETE FROM notifications WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (m *MySQL) ClearNotifications(ctx context.Context) (int, error) {
	res, err := m.db.ExecContext(ctx, "DELETE FROM notifications")
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (m *MySQL) AdminPMConversations(ctx context.Context, keyword string, offset, limit int) ([]AdminPMConversation, int, error) {
	cond := ""
	args := []any{}
	if keyword != "" {
		cond = " WHERE (ua.nickname LIKE ? OR ua.username LIKE ? OR ub.nickname LIKE ? OR ub.username LIKE ?)"
		like := "%" + keyword + "%"
		args = append(args, like, like, like, like)
	}
	const base = ` FROM social_pms c INNER JOIN users ua ON ua.id = c.user_a INNER JOIN users ub ON ub.id = c.user_b`
	var total int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*)"+base+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT c.id, c.last_message_id, c.last_at, c.created_at,
	    ua.id, COALESCE(ua.username, ''), COALESCE(ua.nickname, ''), COALESCE(ua.avatar, ''),
	    ub.id, COALESCE(ub.username, ''), COALESCE(ub.nickname, ''), COALESCE(ub.avatar, ''),
	    (SELECT COUNT(*) FROM social_pm_messages x WHERE x.conv_id = c.id),
	    (SELECT COALESCE(x.content, '') FROM social_pm_messages x WHERE x.conv_id = c.id ORDER BY x.id DESC LIMIT 1),
	    (SELECT COALESCE(x.image, '') FROM social_pm_messages x WHERE x.conv_id = c.id ORDER BY x.id DESC LIMIT 1)` +
		base + cond + " ORDER BY c.last_message_id DESC, c.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AdminPMConversation{}
	for rows.Next() {
		var (
			c    AdminPMConversation
			last sql.NullString
		)
		if err := rows.Scan(&c.ID, &c.LastMessageID, &last, &c.CreatedAt,
			&c.UserA.ID, &c.UserA.Username, &c.UserA.Nickname, &c.UserA.Avatar,
			&c.UserB.ID, &c.UserB.Username, &c.UserB.Nickname, &c.UserB.Avatar,
			&c.MessageCount, &c.LastContent, &c.LastImage); err != nil {
			return nil, 0, err
		}
		if last.Valid {
			c.LastAt = last.String
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

func (m *MySQL) AdminPMMessages(ctx context.Context, convID int64, keyword string, offset, limit int) ([]AdminPMMessage, int, error) {
	where := []string{"m.conv_id = ?"}
	args := []any{convID}
	if keyword != "" {
		where = append(where, "m.content LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	cond := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM social_pm_messages m"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT m.id, m.conv_id, m.from_user, m.to_user,
	    COALESCE(uf.nickname, ''), COALESCE(uf.username, ''),
	    COALESCE(ut.nickname, ''), COALESCE(ut.username, ''),
	    COALESCE(m.content, ''), COALESCE(m.image, ''), COALESCE(m.msg_type, ''),
	    COALESCE(m.video, ''), COALESCE(m.is_recalled, 0), m.created_at
	  FROM social_pm_messages m
	  LEFT JOIN users uf ON uf.id = m.from_user
	  LEFT JOIN users ut ON ut.id = m.to_user` + cond + " ORDER BY m.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AdminPMMessage{}
	for rows.Next() {
		var (
			p                  AdminPMMessage
			fromNick, fromUser sql.NullString
			toNick, toUser     sql.NullString
		)
		if err := rows.Scan(&p.ID, &p.ConvID, &p.FromUser, &p.ToUser,
			&fromNick, &fromUser, &toNick, &toUser,
			&p.Content, &p.Image, &p.MsgType, &p.Video, &p.IsRecalled, &p.CreatedAt); err != nil {
			return nil, 0, err
		}
		p.FromName = nameOrUser(fromNick, fromUser)
		p.ToName = nameOrUser(toNick, toUser)
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func nameOrUser(nickname, username sql.NullString) string {
	if nickname.Valid && nickname.String != "" {
		return nickname.String
	}
	return username.String
}

func (m *MySQL) DeletePMMessage(ctx context.Context, id int64) (bool, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var convID int64
	err = tx.QueryRowContext(ctx, "SELECT conv_id FROM social_pm_messages WHERE id = ?", id).Scan(&convID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM social_pm_messages WHERE id = ?", id); err != nil {
		return false, err
	}
	var (
		newLast int64
		lastAt  sql.NullString
	)
	if err := tx.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(id), 0) FROM social_pm_messages WHERE conv_id = ?", convID).Scan(&newLast); err != nil {
		return false, err
	}
	if newLast > 0 {
		if err := tx.QueryRowContext(ctx, "SELECT created_at FROM social_pm_messages WHERE id = ?", newLast).
			Scan(&lastAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE social_pms SET last_message_id = ?, last_at = ? WHERE id = ?",
		newLast, nullableString(lastAt), convID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func nullableString(v sql.NullString) any {
	if v.Valid {
		return v.String
	}
	return nil
}

func (m *MySQL) ClearPMConversation(ctx context.Context, convID int64) (int, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_pm_messages WHERE conv_id = ?", convID).Scan(&n); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM social_pm_messages WHERE conv_id = ?", convID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE social_pms SET last_message_id = 0, last_at = NULL WHERE id = ?", convID); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

func (m *MySQL) SetUserTags(ctx context.Context, userID int64, tags string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET tags = ? WHERE id = ?", tags, userID)
	return err
}

func (m *MySQL) AllUserTags(ctx context.Context) ([]string, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT tags FROM users WHERE COALESCE(tags, '') <> ''")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var tags string
		if err := rows.Scan(&tags); err != nil {
			return nil, err
		}
		out = append(out, tags)
	}
	return out, rows.Err()
}

func (m *MySQL) SetSettingValue(ctx context.Context, key, value string) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT INTO settings (`key`, `value`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `value` = VALUES(`value`)",
		key, value)
	return err
}
