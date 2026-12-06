package store

import (
	"context"
	"sort"
	"strings"
)

var _ LotteryAdminStore = (*Memory)(nil)

func (m *Memory) ListAdminPrizes(_ context.Context) ([]AdminLotteryPrize, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []AdminLotteryPrize{}
	for _, p := range m.lotteryPrizes {
		a := AdminLotteryPrize{
			ID: p.ID, Name: p.Name, CardType: p.CardType, Description: p.Description,
			SortOrder: p.SortOrder, Weight: int64(p.Weight), IsActive: int64(p.IsActive), CreatedAt: p.CreatedAt,
		}
		for _, code := range m.lotteryCodes {
			if code.PrizeID == p.ID {
				a.Total++
				if code.UserID > 0 {
					a.Used++
				}
			}
		}
		if a.Weight <= 0 {
			a.Weight = 100
		}
		a.Left = a.Total - a.Used
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) GetPrizeExists(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.lotteryPrizes {
		if p.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) PrizeNameExists(_ context.Context, name string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.lotteryPrizes {
		if p.Name == name && p.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CreatePrize(_ context.Context, p LotteryPrizeInput) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextLotteryPrize++
	m.lotteryPrizes = append(m.lotteryPrizes, LotteryPrize{
		ID: m.nextLotteryPrize, Name: p.Name, CardType: p.CardType, Description: p.Description,
		SortOrder: p.SortOrder, Weight: int(p.Weight), IsActive: int(p.IsActive), CreatedAt: nowString(),
	})
	return m.nextLotteryPrize, nil
}

func (m *Memory) UpdatePrize(_ context.Context, p LotteryPrizeInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.lotteryPrizes {
		if m.lotteryPrizes[i].ID == p.ID {
			m.lotteryPrizes[i].Name = p.Name
			m.lotteryPrizes[i].CardType = p.CardType
			m.lotteryPrizes[i].Description = p.Description
			m.lotteryPrizes[i].SortOrder = p.SortOrder
			m.lotteryPrizes[i].Weight = int(p.Weight)
			m.lotteryPrizes[i].IsActive = int(p.IsActive)
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) PrizeDrawCount(_ context.Context, prizeID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, d := range m.lotteryDraws {
		if d.PrizeID == prizeID {
			n++
		}
	}
	return n, nil
}

func (m *Memory) DeletePrize(_ context.Context, prizeID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range m.lotteryDraws {
		if d.PrizeID == prizeID {
			return 0, ErrPrizeHasDraws
		}
	}
	n := 0
	keptCodes := m.lotteryCodes[:0]
	for _, code := range m.lotteryCodes {
		if code.PrizeID == prizeID {
			n++
			continue
		}
		keptCodes = append(keptCodes, code)
	}
	m.lotteryCodes = keptCodes
	for i, p := range m.lotteryPrizes {
		if p.ID == prizeID {
			m.lotteryPrizes = append(m.lotteryPrizes[:i], m.lotteryPrizes[i+1:]...)
			break
		}
	}
	return n, nil
}

func (m *Memory) CountPrizeUnused(_ context.Context, prizeID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, code := range m.lotteryCodes {
		if code.PrizeID == prizeID && code.UserID == 0 {
			n++
		}
	}
	return n, nil
}

func (m *Memory) ListAdminCodes(_ context.Context, f AdminCodeFilter) ([]AdminLotteryCode, int, int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := []AdminLotteryCode{}
	for _, code := range m.lotteryCodes {
		if f.PrizeID > 0 && code.PrizeID != f.PrizeID {
			continue
		}
		switch f.Status {
		case "unused":
			if code.UserID != 0 {
				continue
			}
		case "used":
			if code.UserID == 0 {
				continue
			}
		}
		if f.Keyword != "" && !strings.Contains(strings.ToLower(code.Code), strings.ToLower(f.Keyword)) {
			continue
		}
		item := AdminLotteryCode{
			ID: code.ID, PrizeID: code.PrizeID, Code: code.Code, UserID: code.UserID,
			CreatedAt: code.CreatedAt,
		}
		for _, p := range m.lotteryPrizes {
			if p.ID == code.PrizeID {
				item.PrizeName, item.CardType = p.Name, p.CardType
				break
			}
		}
		if code.UserID > 0 {
			item.Status = "used"
			if u := m.users[code.UserID]; u != nil {
				if u.Nickname != "" {
					item.UserNickname = u.Nickname
				} else {
					item.UserNickname = u.Username
				}
			}
		} else {
			item.Status = "unused"
		}
		if code.UsedAt != nil {
			item.UsedAt = *code.UsedAt
		}
		all = append(all, item)
	}
	unused, used := 0, 0
	for _, code := range m.lotteryCodes {
		if code.UserID == 0 {
			unused++
		} else {
			used++
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := len(all)
	if f.Offset > total {
		f.Offset = total
	}
	end := f.Offset + f.Limit
	if end > total {
		end = total
	}
	return all[f.Offset:end], total, unused, used, nil
}

func (m *Memory) ImportCodes(_ context.Context, prizeID int64, codes []string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	exists := map[string]bool{}
	for _, c := range m.lotteryCodes {
		exists[c.Code] = true
	}
	added := 0
	for _, code := range codes {
		if exists[code] {
			continue
		}
		exists[code] = true
		m.nextLotteryCode++
		m.lotteryCodes = append(m.lotteryCodes, LotteryCode{ID: m.nextLotteryCode, PrizeID: prizeID, Code: code, CreatedAt: nowString()})
		added++
	}
	return added, nil
}

func (m *Memory) DeleteCodes(_ context.Context, prizeID int64, status string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if status == "all" {
		if prizeID <= 0 {
			return 0, nil
		}
		n := 0
		keptCodes := m.lotteryCodes[:0]
		for _, code := range m.lotteryCodes {
			if code.PrizeID == prizeID {
				n++
				continue
			}
			keptCodes = append(keptCodes, code)
		}
		m.lotteryCodes = keptCodes
		keptDraws := m.lotteryDraws[:0]
		for _, d := range m.lotteryDraws {
			if d.PrizeID != prizeID {
				keptDraws = append(keptDraws, d)
			}
		}
		m.lotteryDraws = keptDraws
		return n, nil
	}
	kept := m.lotteryCodes[:0]
	n := 0
	for _, code := range m.lotteryCodes {
		match := code.PrizeID == prizeID || prizeID == 0
		if status == "used" {
			match = match && code.UserID > 0
		} else {
			match = match && code.UserID == 0
		}
		if match {
			n++
			continue
		}
		kept = append(kept, code)
	}
	m.lotteryCodes = kept
	return n, nil
}

func (m *Memory) ListAdminDraws(_ context.Context, prizeID int64, keyword string, offset, limit int) ([]AdminLotteryDraw, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	all := []AdminLotteryDraw{}
	for _, d := range m.lotteryDraws {
		if prizeID > 0 && d.PrizeID != prizeID {
			continue
		}
		item := AdminLotteryDraw{ID: d.ID, UserID: d.UserID, Code: d.Code, CreatedAt: d.CreatedAt}
		if u := m.users[d.UserID]; u != nil {
			item.Username = u.Username
			item.Nickname = u.Nickname
			if item.Nickname == "" {
				item.Nickname = u.Username
			}
		}
		for _, p := range m.lotteryPrizes {
			if p.ID == d.PrizeID {
				item.PrizeName, item.CardType = p.Name, p.CardType
				break
			}
		}
		if kw != "" && !strings.Contains(strings.ToLower(item.Code), kw) &&
			!strings.Contains(strings.ToLower(item.Username), kw) &&
			!strings.Contains(strings.ToLower(item.Nickname), kw) {
			continue
		}
		all = append(all, item)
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

func (m *Memory) lotteryUserForUpdate(userID int64) (*LotteryUser, error) {
	if u, ok := m.lotteryUsers[userID]; ok {
		return u, nil
	}
	if _, ok := m.users[userID]; !ok {
		return nil, ErrNotFound
	}
	u := &LotteryUser{ID: userID, Quota: -1}
	m.lotteryUsers[userID] = u
	return u, nil
}

func (m *Memory) SetUserQuota(_ context.Context, userID, quota int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, err := m.lotteryUserForUpdate(userID)
	if err != nil {
		return err
	}
	u.Quota = int(quota)
	return nil
}

func (m *Memory) SetAllQuota(_ context.Context, quota int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for id := range m.users {
		u, _ := m.lotteryUserForUpdate(id)
		u.Quota = int(quota)
		n++
	}
	return n, nil
}

func (m *Memory) ResetUserQuota(_ context.Context, userID int64, daily bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, err := m.lotteryUserForUpdate(userID)
	if err != nil {
		return err
	}
	now := nowString()
	u.ResetAt = &now
	if daily {
		u.DayResetAt = &now
	}
	return nil
}

func (m *Memory) ResetAllQuotas(_ context.Context, daily bool) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := nowString()
	n := 0
	for id := range m.users {
		u, _ := m.lotteryUserForUpdate(id)
		u.ResetAt = &now
		if daily {
			u.DayResetAt = &now
		}
		n++
	}
	return n, nil
}

func (m *Memory) ActivityReset(_ context.Context, mode string, releaseCodes, clearNotices bool) (*ActivityResetResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := &ActivityResetResult{Mode: mode}
	now := nowString()
	for id := range m.users {
		u, _ := m.lotteryUserForUpdate(id)
		if mode == "daily" {
			u.DayResetAt = &now
		} else {
			u.ResetAt = &now
			if mode == "activity" {
				u.DayResetAt = &now
			}
		}
		res.Users++
	}
	if mode == "daily" {
		return res, nil
	}
	if mode == "activity" {
		res.DrawsDeleted = len(m.lotteryDraws)
		m.lotteryDraws = nil
		if releaseCodes {
			for i := range m.lotteryCodes {
				if m.lotteryCodes[i].UserID != 0 {
					m.lotteryCodes[i].UserID = 0
					m.lotteryCodes[i].UsedAt = nil
					res.CodesReleased++
				}
			}
		}
		if clearNotices {
			kept := m.notifRows[:0]
			for _, n := range m.notifRows {
				if n.Type == "lottery" {
					res.NoticesDeleted++
					continue
				}
				kept = append(kept, n)
			}
			m.notifRows = kept
		}
	}
	return res, nil
}
