package store

import (
	"context"
	"sort"
	"strings"
	"time"
)

var _ ContentStore = (*Memory)(nil)

// Seed helpers for tests and local fixtures. IDs are assigned when zero.

func (m *Memory) AddCategory(c Category) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c.ID == 0 {
		m.nextCategory++
		c.ID = m.nextCategory
	}
	if c.CreatedAt == "" {
		c.CreatedAt = nowString()
	}
	m.categories = append(m.categories, c)
	return c.ID
}

func (m *Memory) AddApp(a App) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a.ID == 0 {
		m.nextApp++
		a.ID = m.nextApp
	}
	if a.CreatedAt == "" {
		a.CreatedAt = nowString()
	}
	if a.UpdatedAt == "" {
		a.UpdatedAt = a.CreatedAt
	}
	if a.Screenshots == nil {
		a.Screenshots = []string{}
	}
	m.apps = append(m.apps, a)
	return a.ID
}

func (m *Memory) AddPanLink(l PanLink) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l.ID == 0 {
		m.nextLink++
		l.ID = m.nextLink
	}
	m.panLinks = append(m.panLinks, l)
	return l.ID
}

func (m *Memory) AddBanner(b Banner) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if b.ID == 0 {
		m.nextBanner++
		b.ID = m.nextBanner
	}
	if b.CreatedAt == "" {
		b.CreatedAt = nowString()
	}
	m.banners = append(m.banners, b)
	return b.ID
}

func (m *Memory) SetSetting(key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[key] = value
}

func (m *Memory) AddContributor(c Contributor) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c.ID == 0 {
		m.nextContributor++
		c.ID = m.nextContributor
	}
	if c.AppNames == nil {
		c.AppNames = []string{}
	}
	m.contributors = append(m.contributors, c)
	return c.ID
}

func nowString() string { return time.Now().Format("2006-01-02 15:04:05") }

func (m *Memory) ListCategories(_ context.Context) ([]Category, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Category, len(m.categories))
	copy(out, m.categories)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ParentID != out[j].ParentID {
			return out[i].ParentID < out[j].ParentID
		}
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) categoryByID(id int64) (Category, bool) {
	for _, c := range m.categories {
		if c.ID == id {
			return c, true
		}
	}
	return Category{}, false
}

func (m *Memory) ListApps(_ context.Context, f AppFilter) ([]App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	subIDs := map[int64]bool{}
	if f.PackID == nil && f.CategoryID > 0 {
		for _, c := range m.categories {
			if c.ParentID == f.CategoryID {
				subIDs[c.ID] = true
			}
		}
	}

	now := time.Now()
	out := []App{}
	for _, a := range m.apps {
		if !f.IncludeInactive && a.IsActive != 1 {
			continue
		}
		if f.PackID != nil {
			if a.PackID == nil || *a.PackID != *f.PackID {
				continue
			}
		} else if f.CategoryID > 0 {
			if len(subIDs) > 0 {
				if a.CategoryID == nil || (!subIDs[*a.CategoryID] && *a.CategoryID != f.CategoryID) {
					continue
				}
			} else if a.CategoryID == nil || *a.CategoryID != f.CategoryID {
				continue
			}
		}
		if f.Keyword != "" && !strings.Contains(strings.ToLower(a.Name), strings.ToLower(f.Keyword)) {
			continue
		}
		c := a
		c.IsNew = 0
		if c.NewUntil != nil {
			if t, err := time.ParseInLocation("2006-01-02 15:04:05", *c.NewUntil, time.Local); err == nil && t.After(now) {
				c.IsNew = 1
			}
		}
		c.CategoryName, c.CategoryColor = nil, nil
		if c.CategoryID != nil {
			if cat, ok := m.categoryByID(*c.CategoryID); ok {
				name, color := cat.Name, cat.Color
				c.CategoryName, c.CategoryColor = &name, &color
			}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsTop != b.IsTop {
			return a.IsTop > b.IsTop
		}
		if a.IsNew != b.IsNew {
			return a.IsNew > b.IsNew
		}
		if da, db := appDate(a), appDate(b); da != db {
			return da > db
		}
		return a.ID > b.ID
	})
	return out, nil
}

func appDate(a App) string {
	if a.ReleaseDate != "" {
		return a.ReleaseDate
	}
	if len(a.CreatedAt) >= 10 {
		return a.CreatedAt[:10]
	}
	return a.CreatedAt
}

func (m *Memory) GetAppDetail(_ context.Context, id int64, includeInactive bool) (*AppDetail, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var found *App
	for i := range m.apps {
		if m.apps[i].ID == id && (includeInactive || m.apps[i].IsActive == 1) {
			c := m.apps[i]
			found = &c
			break
		}
	}
	if found == nil {
		return nil, ErrNotFound
	}
	d := &AppDetail{App: *found}
	if d.CategoryID != nil {
		if cat, ok := m.categoryByID(*d.CategoryID); ok {
			name := cat.Name
			d.CategoryName = &name
		}
	}
	d.PanLinks = []PanLink{}
	for _, l := range m.panLinks {
		if l.AppID == id && l.IsActive == 1 {
			d.PanLinks = append(d.PanLinks, l)
		}
	}
	sort.SliceStable(d.PanLinks, func(i, j int) bool {
		if d.PanLinks[i].SortOrder != d.PanLinks[j].SortOrder {
			return d.PanLinks[i].SortOrder < d.PanLinks[j].SortOrder
		}
		return d.PanLinks[i].ID < d.PanLinks[j].ID
	})
	d.PackItems = []PackItem{}
	for _, a := range m.apps {
		if a.PackID != nil && *a.PackID == id && a.IsActive == 1 {
			d.PackItems = append(d.PackItems, PackItem{
				ID: a.ID, Name: a.Name, Icon: a.Icon, Version: a.Version,
				DownloadCount: a.DownloadCount, SortOrder: a.SortOrder,
			})
		}
	}
	sort.SliceStable(d.PackItems, func(i, j int) bool {
		if d.PackItems[i].SortOrder != d.PackItems[j].SortOrder {
			return d.PackItems[i].SortOrder < d.PackItems[j].SortOrder
		}
		return d.PackItems[i].ID < d.PackItems[j].ID
	})
	if d.PackID != nil {
		for i := range m.apps {
			if m.apps[i].ID == *d.PackID {
				d.ParentPack = &ParentPack{ID: m.apps[i].ID, Name: m.apps[i].Name, Icon: m.apps[i].Icon}
				break
			}
		}
	}
	return d, nil
}

func (m *Memory) ListBanners(_ context.Context) ([]Banner, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Banner{}
	for _, b := range m.banners {
		if b.IsActive != 1 {
			continue
		}
		c := b
		c.AppName = nil
		if c.AppID != nil {
			for i := range m.apps {
				if m.apps[i].ID == *c.AppID {
					name := m.apps[i].Name
					c.AppName = &name
					break
				}
			}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) ClickLink(_ context.Context, linkID int64, _, _, _ string) (*PanLink, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.panLinks {
		if m.panLinks[i].ID != linkID || m.panLinks[i].IsActive != 1 {
			continue
		}
		l := m.panLinks[i]
		m.clicks = append(m.clicks, memoryClick{linkID: linkID, createdAt: time.Now()})
		if l.AppID > 0 {
			for j := range m.apps {
				if m.apps[j].ID == l.AppID {
					m.apps[j].DownloadCount++
					break
				}
			}
		}
		return &l, nil
	}
	return nil, ErrNotFound
}

func (m *Memory) GetSetting(_ context.Context, key string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.settings[key]
	return v, ok, nil
}

func (m *Memory) ListContributors(_ context.Context) ([]Contributor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Contributor, 0, len(m.contributors))
	for _, c := range m.contributors {
		row := c
		row.AppNames = []string{}
		for _, a := range m.apps {
			if a.IsActive == 1 && strings.TrimSpace(a.ContributorQQ) == strings.TrimSpace(c.QQ) {
				row.AppNames = append(row.AppNames, a.Name)
			}
		}
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) InsertCrashReport(_ context.Context, r CrashReport) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextCrash++
	r.ID = m.nextCrash
	r.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	m.crashReports = append(m.crashReports, r)
	return nil
}

func (m *Memory) InsertHarmReport(_ context.Context, r HarmReport) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextHarm++
	r.ID = m.nextHarm
	r.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	m.harmReports = append(m.harmReports, memoryHarm{HarmReport: r, createdAt: time.Now()})
	return nil
}

func (m *Memory) CountHarmReports(_ context.Context, ip string, appID *int64, since time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, h := range m.harmReports {
		if h.IP != ip || !h.createdAt.After(since) {
			continue
		}
		if appID != nil && h.AppID != *appID {
			continue
		}
		n++
	}
	return n, nil
}

func (m *Memory) Stats(_ context.Context) (*Stats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := &Stats{
		TopLinks:     []StatsTopLink{},
		TopApps:      []StatsTopApp{},
		TopAppsToday: []StatsTopApp{},
	}
	s.TotalApps = int64(len(m.apps))
	for _, a := range m.apps {
		s.TotalDownloads += a.DownloadCount
	}
	s.TotalClicks = int64(len(m.clicks))

	today := time.Now().Format("2006-01-02")
	linkCnt := map[int64]int64{}
	appCnt := map[int64]int64{}
	appTodayCnt := map[int64]int64{}
	for _, c := range m.clicks {
		var appID int64
		ok := false
		for i := range m.panLinks {
			if m.panLinks[i].ID == c.linkID {
				appID, ok = m.panLinks[i].AppID, true
				break
			}
		}
		if !ok {
			continue
		}
		linkCnt[c.linkID]++
		if appID > 0 {
			appCnt[appID]++
			if c.createdAt.Format("2006-01-02") == today {
				appTodayCnt[appID]++
			}
		}
		if c.createdAt.Format("2006-01-02") == today {
			s.TodayClicks++
		}
	}
	for id, cnt := range linkCnt {
		label := ""
		for i := range m.panLinks {
			if m.panLinks[i].ID == id {
				label = m.panLinks[i].Label
			}
		}
		s.TopLinks = append(s.TopLinks, StatsTopLink{ID: id, Label: label, Cnt: cnt})
	}
	sortTopLinks(s.TopLinks)
	if len(s.TopLinks) > 10 {
		s.TopLinks = s.TopLinks[:10]
	}
	for id, cnt := range appCnt {
		if a, ok := m.appByID(id); ok {
			s.TopApps = append(s.TopApps, StatsTopApp{ID: id, Name: a.Name, Icon: a.Icon, Cnt: cnt})
		}
	}
	sortTopApps(s.TopApps)
	if len(s.TopApps) > 10 {
		s.TopApps = s.TopApps[:10]
	}
	for id, cnt := range appTodayCnt {
		if a, ok := m.appByID(id); ok {
			s.TopAppsToday = append(s.TopAppsToday, StatsTopApp{ID: id, Name: a.Name, Icon: a.Icon, Cnt: cnt})
		}
	}
	sortTopApps(s.TopAppsToday)
	if len(s.TopAppsToday) > 10 {
		s.TopAppsToday = s.TopAppsToday[:10]
	}
	return s, nil
}

func (m *Memory) appByID(id int64) (App, bool) {
	for _, a := range m.apps {
		if a.ID == id {
			return a, true
		}
	}
	return App{}, false
}

func sortTopLinks(v []StatsTopLink) {
	sort.SliceStable(v, func(i, j int) bool {
		if v[i].Cnt != v[j].Cnt {
			return v[i].Cnt > v[j].Cnt
		}
		return v[i].ID < v[j].ID
	})
}

func sortTopApps(v []StatsTopApp) {
	sort.SliceStable(v, func(i, j int) bool {
		if v[i].Cnt != v[j].Cnt {
			return v[i].Cnt > v[j].Cnt
		}
		return v[i].ID < v[j].ID
	})
}
