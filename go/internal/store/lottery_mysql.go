package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
)

var _ LotteryStore = (*MySQL)(nil)

func (m *MySQL) GetLotteryUser(ctx context.Context, userID int64) (*LotteryUser, error) {
	return getLotteryUser(ctx, m.db, userID)
}

type lotteryQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func getLotteryUser(ctx context.Context, q lotteryQueryer, userID int64) (*LotteryUser, error) {
	var (
		u        LotteryUser
		reset    sql.NullString
		dayReset sql.NullString
	)
	err := q.QueryRowContext(ctx,
		"SELECT id, COALESCE(lottery_quota, -1), lottery_reset_at, lottery_day_reset_at FROM users WHERE id = ?",
		userID).Scan(&u.ID, &u.Quota, &reset, &dayReset)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if reset.Valid {
		v := reset.String
		u.ResetAt = &v
	}
	if dayReset.Valid {
		v := dayReset.String
		u.DayResetAt = &v
	}
	return &u, nil
}

func (m *MySQL) ListLotteryPrizes(ctx context.Context) ([]LotteryPrize, error) {
	const q = `SELECT p.id, p.name, COALESCE(p.card_type, ''), COALESCE(p.weight, 0),
	    (SELECT COUNT(*) FROM lottery_codes c WHERE c.prize_id = p.id AND c.user_id = 0)
	  FROM lottery_prizes p WHERE p.is_active = 1 ORDER BY p.sort_order ASC, p.id ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LotteryPrize{}
	for rows.Next() {
		var p LotteryPrize
		if err := rows.Scan(&p.ID, &p.Name, &p.CardType, &p.Weight, &p.Left); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (m *MySQL) ListLotteryRecords(ctx context.Context, userID int64, offset, limit int) ([]LotteryRecord, int, error) {
	var total int
	if err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws WHERE user_id = ?", userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	const q = `SELECT d.id, d.prize_id, COALESCE(p.name, ''), COALESCE(p.card_type, ''),
	    d.code, d.created_at
	  FROM lottery_draws d LEFT JOIN lottery_prizes p ON p.id = d.prize_id
	  WHERE d.user_id = ? ORDER BY d.id DESC LIMIT ? OFFSET ?`
	rows, err := m.db.QueryContext(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []LotteryRecord{}
	for rows.Next() {
		var r LotteryRecord
		if err := rows.Scan(&r.ID, &r.PrizeID, &r.PrizeName, &r.CardType, &r.Code, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (m *MySQL) LotteryCounts(ctx context.Context, userID int64, dayStart, dayEnd, weekStart, weekEnd string) (int, int, int, error) {
	u, err := getLotteryUser(ctx, m.db, userID)
	if err != nil {
		return 0, 0, 0, err
	}
	total, today, week, err := lotteryCountsForUser(ctx, m.db, u, dayStart, dayEnd, weekStart, weekEnd)
	return total, today, week, err
}

func lotteryCountsForUser(ctx context.Context, q lotteryQueryer, u *LotteryUser, dayStart, dayEnd, weekStart, weekEnd string) (int, int, int, error) {
	var (
		total, today, week int
	)
	where, args := resetWhere("d.user_id = ?", u)
	if err := q.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws d WHERE "+where, args...).Scan(&total); err != nil {
		return 0, 0, 0, err
	}
	if err := q.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws d WHERE d.user_id = ? AND d.created_at >= ? AND d.created_at < ?"+
			dayResetClause(u), append([]any{u.ID, dayStart, dayEnd}, resetArgs(u)...)...).Scan(&today); err != nil {
		return 0, 0, 0, err
	}
	if err := q.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws d WHERE d.user_id = ? AND d.created_at >= ? AND d.created_at < ?"+
			dayResetClause(u), append([]any{u.ID, weekStart, weekEnd}, resetArgs(u)...)...).Scan(&week); err != nil {
		return 0, 0, 0, err
	}
	return total, today, week, nil
}

func resetWhere(base string, u *LotteryUser) (string, []any) {
	args := []any{u.ID}
	if u.ResetAt == nil {
		return base, args
	}
	return base + " AND d.created_at > ?", append(args, *u.ResetAt)
}

func dayResetClause(u *LotteryUser) string {
	if u.DayResetAt == nil {
		return ""
	}
	return " AND d.created_at > ?"
}

func resetArgs(u *LotteryUser) []any {
	if u.DayResetAt == nil {
		return nil
	}
	return []any{*u.DayResetAt}
}

func (m *MySQL) LotteryGlobalCount(ctx context.Context, start, end string) (int, error) {
	var n int
	err := m.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws WHERE created_at >= ? AND created_at < ?", start, end).Scan(&n)
	return n, err
}

func (m *MySQL) LastLotteryDrawAt(ctx context.Context, userID int64) (string, bool, error) {
	var last string
	err := m.db.QueryRowContext(ctx,
		"SELECT created_at FROM lottery_draws WHERE user_id = ? ORDER BY id DESC LIMIT 1", userID).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return last, true, nil
}

func (m *MySQL) DrawLottery(ctx context.Context, req LotteryDrawRequest) (*LotteryDrawResult, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Serialize HTTP draws on the settings row so daily_total_limit is stable.
	var settingsID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM settings WHERE `key` = 'lottery_config' FOR UPDATE").Scan(&settingsID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	u, err := getLotteryUser(ctx, tx, req.UserID)
	if err != nil {
		return nil, err
	}
	total, today, week, err := lotteryCountsForUser(ctx, tx, u, req.DayStart, req.DayEnd, req.WeekStart, req.WeekEnd)
	if err != nil {
		return nil, err
	}
	quota := u.Quota
	if quota < 0 {
		quota = req.DefaultPerUser
	}
	if req.DailyTotalLimit > 0 {
		n, err := countGlobalBetween(ctx, tx, req.DayStart, req.DayEnd)
		if err != nil {
			return nil, err
		}
		if n >= req.DailyTotalLimit {
			return nil, &LotteryLimitError{Kind: "total"}
		}
	}
	if req.DailyLimit > 0 && today >= req.DailyLimit {
		return nil, &LotteryLimitError{Kind: "daily"}
	}
	if req.WeekLimit > 0 && week >= req.WeekLimit {
		return nil, &LotteryLimitError{Kind: "week"}
	}
	if quota-total <= 0 {
		return nil, &LotteryLimitError{Kind: "quota"}
	}

	prizes, err := txPrizes(ctx, tx)
	if err != nil {
		return nil, err
	}
	pool := make([]LotteryPrize, 0, len(prizes))
	weightTotal := 0
	for _, p := range prizes {
		if p.Left <= 0 {
			continue
		}
		w := p.Weight
		if w <= 0 {
			w = 100
		}
		p.Weight = w
		pool = append(pool, p)
		weightTotal += w
	}
	if weightTotal <= 0 {
		return nil, ErrLotteryNoStock
	}
	pick, err := weightedPick(pool, weightTotal)
	if err != nil {
		return nil, err
	}

	var (
		codeID, prizeID    int64
		code, pname, ptype string
	)
	err = tx.QueryRowContext(ctx,
		`SELECT c.id, c.code, p.id, p.name, COALESCE(p.card_type, '')
		   FROM lottery_codes c INNER JOIN lottery_prizes p ON p.id = c.prize_id
		  WHERE c.user_id = 0 AND p.id = ?
		  ORDER BY RAND() LIMIT 1 FOR UPDATE`, pick.ID).
		Scan(&codeID, &code, &prizeID, &pname, &ptype)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrLotteryNoStock
	}
	if err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx,
		"UPDATE lottery_codes SET user_id = ?, used_at = NOW() WHERE id = ? AND user_id = 0", req.UserID, codeID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, ErrLotteryNoStock
	}
	res, err = tx.ExecContext(ctx,
		"INSERT INTO lottery_draws (user_id, prize_id, code_id, code, created_at) VALUES (?, ?, ?, ?, NOW())",
		req.UserID, prizeID, codeID, code)
	if err != nil {
		return nil, err
	}
	drawID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &LotteryDrawResult{ID: drawID, PrizeID: prizeID, PrizeName: pname, CardType: ptype, Code: code}, nil
}

func txPrizes(ctx context.Context, q lotteryQueryer) ([]LotteryPrize, error) {
	const sqlText = `SELECT p.id, p.name, COALESCE(p.card_type, ''), COALESCE(p.weight, 0),
	    (SELECT COUNT(*) FROM lottery_codes c WHERE c.prize_id = p.id AND c.user_id = 0)
	  FROM lottery_prizes p WHERE p.is_active = 1 ORDER BY p.sort_order ASC, p.id ASC`
	rows, err := q.QueryContext(ctx, sqlText)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LotteryPrize{}
	for rows.Next() {
		var p LotteryPrize
		if err := rows.Scan(&p.ID, &p.Name, &p.CardType, &p.Weight, &p.Left); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func countGlobalBetween(ctx context.Context, q lotteryQueryer, start, end string) (int, error) {
	var n int
	err := q.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM lottery_draws WHERE created_at >= ? AND created_at < ?", start, end).Scan(&n)
	return n, err
}

func weightedPick(pool []LotteryPrize, total int) (LotteryPrize, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(total)))
	if err != nil {
		return LotteryPrize{}, err
	}
	r := int(n.Int64()) + 1
	for _, p := range pool {
		r -= p.Weight
		if r <= 0 {
			return p, nil
		}
	}
	return pool[len(pool)-1], nil
}
