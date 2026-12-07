package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ CommentStore = (*MySQL)(nil)

// nickname falls back to username like user_brief(); a deleted user row yields
// the empty string instead of an error (LEFT JOIN).
const commentColumns = `c.id, c.user_id, COALESCE(NULLIF(u.nickname, ''), u.username, ''),
	COALESCE(u.avatar, ''), c.rating, c.content, c.created_at`

func scanComment(row rowScanner) (*Comment, error) {
	var (
		c      Comment
		rating sql.NullInt64
	)
	if err := row.Scan(&c.ID, &c.UserID, &c.Nickname, &c.Avatar, &rating, &c.Content, &c.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}
	if rating.Valid {
		v := rating.Int64
		c.Rating = &v
	}
	return &c, nil
}

func (m *MySQL) ListComments(ctx context.Context, appID int64, page, size int) ([]Comment, int64, error) {
	var total int64
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM app_comments WHERE app_id = ? AND is_deleted = 0", appID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := m.db.QueryContext(ctx,
		"SELECT "+commentColumns+" FROM app_comments c LEFT JOIN users u ON u.id = c.user_id"+
			" WHERE c.app_id = ? AND c.is_deleted = 0 ORDER BY c.id DESC LIMIT ? OFFSET ?",
		appID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Comment{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *c)
	}
	return out, total, rows.Err()
}

func (m *MySQL) AvgRating(ctx context.Context, appID int64) (float64, error) {
	var avg float64
	err := m.db.QueryRowContext(ctx,
		"SELECT COALESCE(ROUND(AVG(rating), 1), 0) FROM app_comments"+
			" WHERE app_id = ? AND is_deleted = 0 AND rating IS NOT NULL", appID).Scan(&avg)
	return avg, err
}

func (m *MySQL) MyComment(ctx context.Context, appID, userID int64) (*Comment, error) {
	row := m.db.QueryRowContext(ctx,
		"SELECT "+commentColumns+" FROM app_comments c LEFT JOIN users u ON u.id = c.user_id"+
			" WHERE c.app_id = ? AND c.user_id = ? AND c.is_deleted = 0 ORDER BY c.id DESC LIMIT 1",
		appID, userID)
	c, err := scanComment(row)
	if errors.Is(err, ErrCommentNotFound) {
		return nil, nil
	}
	return c, err
}

func (m *MySQL) UpsertComment(ctx context.Context, appID, userID int64, content string, rating *int64) (int64, error) {
	var r any
	if rating != nil {
		r = *rating
	}
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO app_comments (app_id, user_id, rating, content, created_at)
		 VALUES (?, ?, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE rating = VALUES(rating), content = VALUES(content),
		                         is_deleted = 0, created_at = NOW(), id = LAST_INSERT_ID(id)`,
		appID, userID, r, content)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) CountRecentComments(ctx context.Context, userID int64, seconds int) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM app_comments WHERE user_id = ? AND created_at > NOW() - INTERVAL ? SECOND",
		userID, seconds).Scan(&n)
	return n, err
}

func (m *MySQL) CommentOwner(ctx context.Context, id int64) (int64, error) {
	var owner int64
	err := m.db.QueryRowContext(ctx, "SELECT user_id FROM app_comments WHERE id = ?", id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCommentNotFound
	}
	return owner, err
}

func (m *MySQL) DeleteComment(ctx context.Context, id int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE app_comments SET is_deleted = 1 WHERE id = ?", id)
	return err
}

func (m *MySQL) ListAdminComments(ctx context.Context, appID int64, keyword string, page, size int) ([]Comment, int64, error) {
	var (
		where []string
		args  []any
	)
	if appID > 0 {
		where = append(where, "c.app_id = ?")
		args = append(args, appID)
	}
	if keyword != "" {
		where = append(where, "(c.content LIKE ? OR u.nickname LIKE ? OR u.username LIKE ?)")
		like := "%" + keyword + "%"
		args = append(args, like, like, like)
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM app_comments c LEFT JOIN users u ON u.id = c.user_id"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := m.db.QueryContext(ctx,
		"SELECT "+commentColumns+", c.app_id, COALESCE(a.name, ''), c.is_deleted"+
			" FROM app_comments c LEFT JOIN users u ON u.id = c.user_id"+
			" LEFT JOIN apps a ON a.id = c.app_id"+cond+
			" ORDER BY c.id DESC LIMIT ? OFFSET ?", append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Comment{}
	for rows.Next() {
		var c Comment
		var rating sql.NullInt64
		if err := rows.Scan(&c.ID, &c.UserID, &c.Nickname, &c.Avatar, &rating, &c.Content, &c.CreatedAt,
			&c.AppID, &c.AppName, &c.IsDeleted); err != nil {
			return nil, 0, err
		}
		if rating.Valid {
			v := rating.Int64
			c.Rating = &v
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}
