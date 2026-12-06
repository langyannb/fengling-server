package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ LotteryAdminStore = (*MySQL)(nil)

func (m *MySQL) ListAdminPrizes(ctx context.Context) ([]AdminLotteryPrize, error) {
	const q = `SELECT p.id, p.name, COALESCE(p.card_type, ''), COALESCE(p.description, ''),
	    COALESCE(p.sort_order, 0), COALESCE(p.weight, 0), COALESCE(p.is_active, 0), p.created_at,
	    (SELECT COUNT(*) FROM lottery_codes c WHERE c.prize_id = p.id),
	    (SELECT COUNT(*) FROM lottery_codes c WHERE c.prize_id = p.id AND c.user_id > 0)
	  FROM lottery_prizes p ORDER BY p.sort_order ASC, p.id ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminLotteryPrize{}
	for rows.Next() {
		var p AdminLotteryPrize
		if err := rows.Scan(&p.ID, &p.Name, &p.CardType, &p.Description, &p.SortOrder,
			&p.Weight, &p.IsActive, &p.CreatedAt, &p.Total, &p.Used); err != nil {
			return nil, err
		}
		if p.Weight <= 0 {
			p.Weight = 100
		}
		p.Left = p.Total - p.Used
		out = append(out, p)
	}
	return out, rows.Err()
}

func (m *MySQL) GetPrizeExists(ctx context.Context, id int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx, "SELECT 1 FROM lottery_prizes WHERE id = ? LIMIT 1", id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) PrizeNameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM lottery_prizes WHERE name = ? AND id <> ? LIMIT 1", name, excludeID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) CreatePrize(ctx context.Context, p LotteryPrizeInput) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT INTO lottery_prizes (name, card_type, description, sort_order, is_active, weight) VALUES (?, ?, ?, ?, ?, ?)",
		p.Name, p.CardType, p.Description, p.SortOrder, p.IsActive, p.Weight)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdatePrize(ctx context.Context, p LotteryPrizeInput) error {
	_, err := m.db.ExecContext(ctx,
		"UPDATE lottery_prizes SET name = ?, card_type = ?, description = ?, sort_order = ?, is_active = ?, weight = ? WHERE id = ?",
		p.Name, p.CardType, p.Description, p.SortOrder, p.IsActive, p.Weight, p.ID)
	return err
}

func (m *MySQL) PrizeDrawCount(ctx context.Context, prizeID int64) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM lottery_draws WHERE prize_id = ?", prizeID).Scan(&n)
	return n, err
}

func (m *MySQL) DeletePrize(ctx context.Context, prizeID int64) (int, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var draws int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws WHERE prize_id = ?", prizeID).Scan(&draws); err != nil {
		return 0, err
	}
	if draws > 0 {
		return 0, ErrPrizeHasDraws
	}
	var codes int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_codes WHERE prize_id = ?", prizeID).Scan(&codes); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM lottery_codes WHERE prize_id = ?", prizeID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM lottery_prizes WHERE id = ?", prizeID); err != nil {
		return 0, err
	}
	return codes, tx.Commit()
}

func (m *MySQL) CountPrizeUnused(ctx context.Context, prizeID int64) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_codes WHERE prize_id = ? AND user_id = 0", prizeID).Scan(&n)
	return n, err
}

func (m *MySQL) ListAdminCodes(ctx context.Context, f AdminCodeFilter) ([]AdminLotteryCode, int, int, int, error) {
	where := []string{}
	args := []any{}
	if f.PrizeID > 0 {
		where = append(where, "c.prize_id = ?")
		args = append(args, f.PrizeID)
	}
	switch f.Status {
	case "unused":
		where = append(where, "c.user_id = 0")
	case "used":
		where = append(where, "c.user_id > 0")
	}
	if f.Keyword != "" {
		where = append(where, "c.code LIKE ?")
		args = append(args, "%"+f.Keyword+"%")
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total, unused, used int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM lottery_codes c"+cond, args...).Scan(&total); err != nil {
		return nil, 0, 0, 0, err
	}
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_codes WHERE user_id = 0").Scan(&unused); err != nil {
		return nil, 0, 0, 0, err
	}
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_codes WHERE user_id > 0").Scan(&used); err != nil {
		return nil, 0, 0, 0, err
	}
	q := `SELECT c.id, c.prize_id, COALESCE(p.name, ''), COALESCE(p.card_type, ''), c.code,
	    c.user_id, c.used_at, c.created_at, COALESCE(u.nickname, ''), COALESCE(u.username, '')
	  FROM lottery_codes c
	  LEFT JOIN lottery_prizes p ON p.id = c.prize_id
	  LEFT JOIN users u ON u.id = c.user_id` + cond + " ORDER BY c.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	defer rows.Close()
	out := []AdminLotteryCode{}
	for rows.Next() {
		var (
			c        AdminLotteryCode
			usedAt   sql.NullString
			nickname string
			username string
		)
		if err := rows.Scan(&c.ID, &c.PrizeID, &c.PrizeName, &c.CardType, &c.Code,
			&c.UserID, &usedAt, &c.CreatedAt, &nickname, &username); err != nil {
			return nil, 0, 0, 0, err
		}
		if c.UserID > 0 {
			c.Status = "used"
		} else {
			c.Status = "unused"
		}
		if c.UserID > 0 {
			if nickname != "" {
				c.UserNickname = nickname
			} else {
				c.UserNickname = username
			}
		}
		if usedAt.Valid {
			c.UsedAt = usedAt.String
		}
		out = append(out, c)
	}
	return out, total, unused, used, rows.Err()
}

func (m *MySQL) ImportCodes(ctx context.Context, prizeID int64, codes []string) (int, error) {
	added := 0
	const chunk = 500
	for start := 0; start < len(codes); start += chunk {
		end := start + chunk
		if end > len(codes) {
			end = len(codes)
		}
		part := codes[start:end]
		placeholders := strings.TrimSuffix(strings.Repeat("(?, ?),", len(part)), ",")
		args := make([]any, 0, len(part)*2)
		for _, code := range part {
			args = append(args, prizeID, code)
		}
		res, err := m.db.ExecContext(ctx,
			"INSERT IGNORE INTO lottery_codes (prize_id, code) VALUES "+placeholders, args...)
		if err != nil {
			return added, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return added, err
		}
		added += int(n)
	}
	return added, nil
}

func (m *MySQL) DeleteCodes(ctx context.Context, prizeID int64, status string) (int, error) {
	switch status {
	case "all":
		if prizeID <= 0 {
			return 0, nil
		}
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		defer tx.Rollback()
		var n int
		if err := tx.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM lottery_codes WHERE prize_id = ?", prizeID).Scan(&n); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM lottery_draws WHERE prize_id = ?", prizeID); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM lottery_codes WHERE prize_id = ?", prizeID); err != nil {
			return 0, err
		}
		return n, tx.Commit()
	case "used":
		where := "user_id > 0"
		args := []any{}
		if prizeID > 0 {
			where += " AND prize_id = ?"
			args = append(args, prizeID)
		}
		res, err := m.db.ExecContext(ctx, "DELETE FROM lottery_codes WHERE "+where, args...)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		return int(n), err
	default: // unused
		where := "user_id = 0"
		args := []any{}
		if prizeID > 0 {
			where += " AND prize_id = ?"
			args = append(args, prizeID)
		}
		res, err := m.db.ExecContext(ctx, "DELETE FROM lottery_codes WHERE "+where, args...)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		return int(n), err
	}
}

func (m *MySQL) ListAdminDraws(ctx context.Context, prizeID int64, keyword string, offset, limit int) ([]AdminLotteryDraw, int, error) {
	where := []string{}
	args := []any{}
	if prizeID > 0 {
		where = append(where, "d.prize_id = ?")
		args = append(args, prizeID)
	}
	if keyword != "" {
		where = append(where, "(d.code LIKE ? OR u.username LIKE ? OR u.nickname LIKE ?)")
		like := "%" + keyword + "%"
		args = append(args, like, like, like)
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws d LEFT JOIN users u ON u.id = d.user_id"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT d.id, d.user_id, COALESCE(u.nickname, ''), COALESCE(u.username, ''),
	    COALESCE(p.name, ''), COALESCE(p.card_type, ''), d.code, d.created_at
	  FROM lottery_draws d LEFT JOIN users u ON u.id = d.user_id
	  LEFT JOIN lottery_prizes p ON p.id = d.prize_id` + cond +
		" ORDER BY d.id DESC LIMIT ? OFFSET ?"
	rows, err := m.db.QueryContext(ctx, q, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AdminLotteryDraw{}
	for rows.Next() {
		var d AdminLotteryDraw
		if err := rows.Scan(&d.ID, &d.UserID, &d.Nickname, &d.Username,
			&d.PrizeName, &d.CardType, &d.Code, &d.CreatedAt); err != nil {
			return nil, 0, err
		}
		if d.Nickname == "" {
			d.Nickname = d.Username
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

func (m *MySQL) SetUserQuota(ctx context.Context, userID, quota int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE users SET lottery_quota = ? WHERE id = ?", quota, userID)
	return err
}

func (m *MySQL) SetAllQuota(ctx context.Context, quota int64) (int, error) {
	res, err := m.db.ExecContext(ctx, "UPDATE users SET lottery_quota = ?", quota)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (m *MySQL) ResetUserQuota(ctx context.Context, userID int64, daily bool) error {
	if daily {
		_, err := m.db.ExecContext(ctx,
			"UPDATE users SET lottery_reset_at = NOW(), lottery_day_reset_at = NOW() WHERE id = ?", userID)
		return err
	}
	_, err := m.db.ExecContext(ctx, "UPDATE users SET lottery_reset_at = NOW() WHERE id = ?", userID)
	return err
}

func (m *MySQL) ResetAllQuotas(ctx context.Context, daily bool) (int, error) {
	q := "UPDATE users SET lottery_reset_at = NOW()"
	if daily {
		q += ", lottery_day_reset_at = NOW()"
	}
	res, err := m.db.ExecContext(ctx, q)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (m *MySQL) ActivityReset(ctx context.Context, mode string, releaseCodes, clearNotices bool) (*ActivityResetResult, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res := &ActivityResetResult{Mode: mode}
	if mode == "daily" {
		r, err := tx.ExecContext(ctx, "UPDATE users SET lottery_day_reset_at = NOW()")
		if err != nil {
			return nil, err
		}
		n, _ := r.RowsAffected()
		res.Users = int(n)
		return res, tx.Commit()
	}
	q := "UPDATE users SET lottery_reset_at = NOW()"
	if mode == "activity" {
		q += ", lottery_day_reset_at = NOW()"
	}
	r, err := tx.ExecContext(ctx, q)
	if err != nil {
		return nil, err
	}
	n, _ := r.RowsAffected()
	res.Users = int(n)
	if mode == "activity" {
		r, err := tx.ExecContext(ctx, "DELETE FROM lottery_draws")
		if err != nil {
			return nil, err
		}
		d, _ := r.RowsAffected()
		res.DrawsDeleted = int(d)
		if releaseCodes {
			r, err := tx.ExecContext(ctx,
				"UPDATE lottery_codes SET user_id = 0, used_at = NULL WHERE user_id <> 0")
			if err != nil {
				return nil, err
			}
			c, _ := r.RowsAffected()
			res.CodesReleased = int(c)
		}
		if clearNotices {
			r, err := tx.ExecContext(ctx, "DELETE FROM notifications WHERE type = 'lottery'")
			if err != nil {
				return nil, err
			}
			nn, _ := r.RowsAffected()
			res.NoticesDeleted = int(nn)
		}
	}
	return res, tx.Commit()
}
