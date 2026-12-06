package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ ProfileStore = (*MySQL)(nil)

func (m *MySQL) UpdateUserProfile(ctx context.Context, id int64, nickname, bio, avatar *string) error {
	var (
		sets []string
		args []any
	)
	if nickname != nil {
		sets = append(sets, "nickname = ?")
		args = append(args, *nickname)
	}
	if bio != nil {
		sets = append(sets, "bio = ?")
		args = append(args, *bio)
	}
	if avatar != nil {
		sets = append(sets, "avatar = ?")
		args = append(args, *avatar)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE users SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) UpdateUserPassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET password = ? WHERE id = ?", passwordHash, id)
	return err
}

func (m *MySQL) EmailUsedByOther(ctx context.Context, email string, userID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx, "SELECT 1 FROM users WHERE email = ? AND id <> ? LIMIT 1", email, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) UpdateUserEmail(ctx context.Context, id int64, email string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET email = ?, email_verified = 1 WHERE id = ?", email, id)
	return err
}

func (m *MySQL) SetAvatarIfEmpty(ctx context.Context, id int64, avatar string) error {
	_, err := m.db.ExecContext(ctx,
		"UPDATE users SET avatar = ? WHERE id = ? AND (avatar IS NULL OR avatar = '')", avatar, id)
	return err
}

func (m *MySQL) CountUserMessages(ctx context.Context, userID int64) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM social_messages WHERE user_id = ? AND is_recalled = 0", userID).Scan(&n)
	return n, err
}

func (m *MySQL) CountSameGroups(ctx context.Context, a, b int64) (int, error) {
	const q = `SELECT COUNT(DISTINCT m1.group_id) FROM social_messages m1
	  INNER JOIN social_messages m2 ON m1.group_id = m2.group_id
	  WHERE m1.user_id = ? AND m2.user_id = ?`
	var n int
	err := m.db.QueryRowContext(ctx, q, a, b).Scan(&n)
	return n, err
}

func (m *MySQL) FindConversationID(ctx context.Context, a, b int64) (int64, error) {
	if a == b {
		return 0, nil
	}
	if a > b {
		a, b = b, a
	}
	var id int64
	err := m.db.QueryRowContext(ctx,
		"SELECT id FROM social_pms WHERE user_a = ? AND user_b = ?", a, b).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (m *MySQL) UserMuteState(ctx context.Context, userID, groupID int64) (*MuteState, error) {
	const q = `SELECT id, group_id, until_at, COALESCE(reason, ''),
	  (until_at IS NOT NULL AND until_at <= NOW())
	  FROM social_user_mutes
	  WHERE user_id = ? AND (group_id = ? OR group_id = 0)
	  ORDER BY group_id DESC LIMIT 1`
	var (
		s       MuteState
		until   sql.NullString
		expired int
	)
	err := m.db.QueryRowContext(ctx, q, userID, groupID).Scan(&s.ID, &s.GroupID, &until, &s.Reason, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if expired == 1 {
		if _, err := m.db.ExecContext(ctx, "DELETE FROM social_user_mutes WHERE id = ?", s.ID); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if until.Valid {
		v := until.String
		s.UntilAt = &v
	}
	return &s, nil
}
