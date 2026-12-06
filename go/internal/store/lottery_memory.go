package store

import (
	"context"
	"sort"
)

var _ LotteryStore = (*Memory)(nil)

func (m *Memory) AddLotteryPrize(p LotteryPrize) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.ID == 0 {
		m.nextLotteryPrize++
		p.ID = m.nextLotteryPrize
	} else if p.ID > m.nextLotteryPrize {
		m.nextLotteryPrize = p.ID
	}
	if p.IsActive == 0 {
		p.IsActive = 1
	}
	if p.CreatedAt == "" {
		p.CreatedAt = nowString()
	}
	m.lotteryPrizes = append(m.lotteryPrizes, p)
	return p.ID
}

func (m *Memory) AddLotteryCode(prizeID int64, code string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextLotteryCode++
	id := m.nextLotteryCode
	m.lotteryCodes = append(m.lotteryCodes, LotteryCode{ID: id, PrizeID: prizeID, Code: code, CreatedAt: nowString()})
	return id
}

func (m *Memory) AddLotteryDraw(d LotteryDraw) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d.ID == 0 {
		m.nextLotteryDraw++
		d.ID = m.nextLotteryDraw
	} else if d.ID > m.nextLotteryDraw {
		m.nextLotteryDraw = d.ID
	}
	if d.CreatedAt == "" {
		d.CreatedAt = nowString()
	}
	m.lotteryDraws = append(m.lotteryDraws, d)
	return d.ID
}

func (m *Memory) SetLotteryUser(userID int64, quota int, resetAt, dayResetAt *string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lotteryUsers[userID] = &LotteryUser{ID: userID, Quota: quota, ResetAt: resetAt, DayResetAt: dayResetAt}
}

func (m *Memory) GetLotteryUser(_ context.Context, userID int64) (*LotteryUser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.lotteryUsers[userID]; ok {
		c := *u
		return &c, nil
	}
	if _, ok := m.users[userID]; !ok {
		return nil, ErrNotFound
	}
	return &LotteryUser{ID: userID, Quota: -1}, nil
}

func (m *Memory) ListLotteryPrizes(_ context.Context) ([]LotteryPrize, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []LotteryPrize{}
	for _, p := range m.lotteryPrizes {
		if p.IsActive != 1 {
			continue
		}
		p.Left = 0
		for _, c := range m.lotteryCodes {
			if c.PrizeID == p.ID && c.UserID == 0 {
				p.Left++
			}
		}
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (m *Memory) ListLotteryRecords(_ context.Context, userID int64, offset, limit int) ([]LotteryRecord, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := []LotteryRecord{}
	for _, d := range m.lotteryDraws {
		if d.UserID != userID {
			continue
		}
		name, cardType := "", ""
		for _, p := range m.lotteryPrizes {
			if p.ID == d.PrizeID {
				name, cardType = p.Name, p.CardType
				break
			}
		}
		all = append(all, LotteryRecord{
			ID: d.ID, PrizeID: d.PrizeID, PrizeName: name, CardType: cardType,
			Code: d.Code, CreatedAt: d.CreatedAt,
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

func (m *Memory) LotteryCounts(_ context.Context, userID int64, dayStart, dayEnd, weekStart, weekEnd string) (int, int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, err := m.lotteryUserLocked(userID)
	if err != nil {
		return 0, 0, 0, err
	}
	total, today, week := lotteryCountsMemory(m.lotteryDraws, u, dayStart, dayEnd, weekStart, weekEnd)
	return total, today, week, nil
}

// lotteryCountsMemory returns (total, today, week).
func lotteryCountsMemory(draws []LotteryDraw, u *LotteryUser, dayStart, dayEnd, weekStart, weekEnd string) (int, int, int) {
	total, today, week := 0, 0, 0
	for _, d := range draws {
		if d.UserID != u.ID {
			continue
		}
		if u.ResetAt != nil && d.CreatedAt <= *u.ResetAt {
			continue
		}
		total++
		if d.CreatedAt >= dayStart && d.CreatedAt < dayEnd &&
			(u.DayResetAt == nil || d.CreatedAt > *u.DayResetAt) {
			today++
		}
		if d.CreatedAt >= weekStart && d.CreatedAt < weekEnd &&
			(u.DayResetAt == nil || d.CreatedAt > *u.DayResetAt) {
			week++
		}
	}
	return total, today, week
}

func (m *Memory) lotteryUserLocked(userID int64) (*LotteryUser, error) {
	if u, ok := m.lotteryUsers[userID]; ok {
		c := *u
		return &c, nil
	}
	if _, ok := m.users[userID]; !ok {
		return nil, ErrNotFound
	}
	return &LotteryUser{ID: userID, Quota: -1}, nil
}

func (m *Memory) LotteryGlobalCount(_ context.Context, start, end string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, d := range m.lotteryDraws {
		if d.CreatedAt >= start && d.CreatedAt < end {
			n++
		}
	}
	return n, nil
}

func (m *Memory) LastLotteryDrawAt(_ context.Context, userID int64) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var last *LotteryDraw
	for i := range m.lotteryDraws {
		d := &m.lotteryDraws[i]
		if d.UserID == userID && (last == nil || d.ID > last.ID) {
			last = d
		}
	}
	if last == nil {
		return "", false, nil
	}
	return last.CreatedAt, true, nil
}

func (m *Memory) DrawLottery(_ context.Context, req LotteryDrawRequest) (*LotteryDrawResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, err := m.lotteryUserLocked(req.UserID)
	if err != nil {
		return nil, err
	}
	total, today, week := lotteryCountsMemory(m.lotteryDraws, u, req.DayStart, req.DayEnd, req.WeekStart, req.WeekEnd)
	quota := u.Quota
	if quota < 0 {
		quota = req.DefaultPerUser
	}
	if req.DailyTotalLimit > 0 {
		n := 0
		for _, d := range m.lotteryDraws {
			if d.CreatedAt >= req.DayStart && d.CreatedAt < req.DayEnd {
				n++
			}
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

	pool := []LotteryPrize{}
	weightTotal := 0
	for _, p := range m.lotteryPrizes {
		if p.IsActive != 1 {
			continue
		}
		left := 0
		for _, c := range m.lotteryCodes {
			if c.PrizeID == p.ID && c.UserID == 0 {
				left++
			}
		}
		if left <= 0 {
			continue
		}
		w := p.Weight
		if w <= 0 {
			w = 100
		}
		p.Left, p.Weight = left, w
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
	codeIdx := -1
	for i := range m.lotteryCodes {
		c := &m.lotteryCodes[i]
		if c.PrizeID == pick.ID && c.UserID == 0 {
			codeIdx = i
			break
		}
	}
	if codeIdx < 0 {
		return nil, ErrLotteryNoStock
	}
	now := nowString()
	code := m.lotteryCodes[codeIdx]
	m.lotteryCodes[codeIdx].UserID = req.UserID
	m.lotteryCodes[codeIdx].UsedAt = &now
	m.nextLotteryDraw++
	drawID := m.nextLotteryDraw
	m.lotteryDraws = append(m.lotteryDraws, LotteryDraw{
		ID: drawID, UserID: req.UserID, PrizeID: pick.ID, CodeID: code.ID,
		Code: code.Code, CreatedAt: now,
	})
	return &LotteryDrawResult{
		ID: drawID, PrizeID: pick.ID, PrizeName: pick.Name, CardType: pick.CardType, Code: code.Code,
	}, nil
}

// MarkLotteryCodeUsed seeds a used code for admin tests.
func (m *Memory) MarkLotteryCodeUsed(codeID, userID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.lotteryCodes {
		if m.lotteryCodes[i].ID == codeID {
			m.lotteryCodes[i].UserID = userID
			at := nowString()
			m.lotteryCodes[i].UsedAt = &at
			return
		}
	}
}
