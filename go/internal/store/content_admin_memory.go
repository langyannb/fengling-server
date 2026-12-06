package store

import (
	"context"
	"encoding/json"
	"strings"
)

var _ ContentAdminStore = (*Memory)(nil)

func decodeScreenshotList(raw string) []string {
	out := []string{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if json.Unmarshal([]byte(raw), &out) != nil {
		return []string{}
	}
	return out
}

func (m *Memory) CategoryExists(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.categories {
		if c.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CategoryNameExists(_ context.Context, name string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.categories {
		if c.Name == name && c.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CreateCategory(_ context.Context, c NewCategory) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextCategory++
	m.categories = append(m.categories, Category{
		ID: m.nextCategory, ParentID: c.ParentID, Name: c.Name, Color: c.Color,
		Icon: c.Icon, SortOrder: c.SortOrder, CreatedAt: nowString(),
	})
	return m.nextCategory, nil
}

func (m *Memory) UpdateCategory(_ context.Context, id int64, u CategoryUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.categories {
		if m.categories[i].ID != id {
			continue
		}
		if u.Name != nil {
			m.categories[i].Name = *u.Name
		}
		if u.Color != nil {
			m.categories[i].Color = *u.Color
		}
		if u.Icon != nil {
			m.categories[i].Icon = *u.Icon
		}
		if u.ParentID != nil {
			m.categories[i].ParentID = *u.ParentID
		}
		if u.SortOrder != nil {
			m.categories[i].SortOrder = *u.SortOrder
		}
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteCategory(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.categories {
		if m.categories[i].ParentID == id {
			m.categories[i].ParentID = 0
		}
	}
	for i := range m.apps {
		if m.apps[i].CategoryID != nil && *m.apps[i].CategoryID == id {
			m.apps[i].CategoryID = nil
			m.apps[i].CategoryName = nil
			m.apps[i].CategoryColor = nil
		}
	}
	for i, c := range m.categories {
		if c.ID == id {
			m.categories = append(m.categories[:i], m.categories[i+1:]...)
			break
		}
	}
	return nil
}

func (m *Memory) AppExists(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.apps {
		if a.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CreateApp(_ context.Context, a NewApp) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextApp++
	m.apps = append(m.apps, App{
		ID: m.nextApp, CategoryID: a.CategoryID, Name: a.Name, Icon: a.Icon,
		Version: a.Version, Description: stringPointer(a.Description),
		Screenshots: decodeScreenshotList(a.Screenshots), ContributorQQ: a.ContributorQQ,
		PackageName: a.PackageName, Rating: a.Rating, SortOrder: a.SortOrder,
		IsActive: a.IsActive, CreatedAt: nowString(), UpdatedAt: nowString(),
		PackID: a.PackID, IsTop: a.IsTop, IsFeatured: a.IsFeatured,
		ReleaseDate: stringPtrVal(a.ReleaseDate), NewUntil: a.NewUntil,
	})
	return m.nextApp, nil
}

func stringPointer(v string) *string {
	return &v
}

func stringPtrVal(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (m *Memory) UpdateApp(_ context.Context, id int64, u AppUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.apps {
		if m.apps[i].ID != id {
			continue
		}
		a := &m.apps[i]
		if u.Name != nil {
			a.Name = *u.Name
		}
		if u.SetCategory {
			a.CategoryID = u.CategoryID
		}
		if u.Icon != nil {
			a.Icon = *u.Icon
		}
		if u.Version != nil {
			a.Version = *u.Version
		}
		if u.Description != nil {
			a.Description = stringPointer(*u.Description)
		}
		if u.Screenshots != nil {
			a.Screenshots = decodeScreenshotList(*u.Screenshots)
		}
		if u.PackageName != nil {
			a.PackageName = *u.PackageName
		}
		if u.Rating != nil {
			a.Rating = *u.Rating
		}
		if u.SortOrder != nil {
			a.SortOrder = *u.SortOrder
		}
		if u.IsActive != nil {
			a.IsActive = *u.IsActive
		}
		if u.SetPack {
			a.PackID = u.PackID
		}
		if u.IsTop != nil {
			a.IsTop = *u.IsTop
		}
		if u.IsFeatured != nil {
			a.IsFeatured = *u.IsFeatured
		}
		if u.ContributorQQ != nil {
			a.ContributorQQ = *u.ContributorQQ
		}
		if u.SetRelease {
			a.ReleaseDate = stringPtrVal(u.ReleaseDate)
		}
		if u.SetNewUntil {
			a.NewUntil = u.NewUntil
		}
		a.UpdatedAt = nowString()
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteApp(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	linkIDs := map[int64]bool{}
	keptLinks := m.panLinks[:0]
	for _, l := range m.panLinks {
		if l.AppID == id {
			linkIDs[l.ID] = true
			continue
		}
		keptLinks = append(keptLinks, l)
	}
	m.panLinks = keptLinks
	keptClicks := m.clicks[:0]
	for _, c := range m.clicks {
		if !linkIDs[c.linkID] {
			keptClicks = append(keptClicks, c)
		}
	}
	m.clicks = keptClicks
	for i := range m.apps {
		if m.apps[i].PackID != nil && *m.apps[i].PackID == id {
			m.apps[i].PackID = nil
		}
	}
	for i := range m.banners {
		if m.banners[i].AppID != nil && *m.banners[i].AppID == id {
			m.banners[i].AppID = nil
			m.banners[i].AppName = nil
		}
	}
	for i, a := range m.apps {
		if a.ID == id {
			m.apps = append(m.apps[:i], m.apps[i+1:]...)
			break
		}
	}
	return nil
}

func (m *Memory) CreateLink(_ context.Context, l NewLink) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextLink++
	m.panLinks = append(m.panLinks, PanLink{
		ID: m.nextLink, AppID: l.AppID, PanType: l.PanType, Label: l.Label,
		URL: l.URL, Password: l.Password, SortOrder: 0, IsActive: 1,
	})
	return m.nextLink, nil
}

func (m *Memory) UpdateLink(_ context.Context, id int64, u LinkUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.panLinks {
		if m.panLinks[i].ID != id {
			continue
		}
		if u.PanType != nil {
			m.panLinks[i].PanType = *u.PanType
		}
		if u.Label != nil {
			m.panLinks[i].Label = *u.Label
		}
		if u.URL != nil {
			m.panLinks[i].URL = *u.URL
		}
		if u.Password != nil {
			m.panLinks[i].Password = *u.Password
		}
		if u.SortOrder != nil {
			m.panLinks[i].SortOrder = *u.SortOrder
		}
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteLink(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	keptClicks := m.clicks[:0]
	for _, c := range m.clicks {
		if c.linkID != id {
			keptClicks = append(keptClicks, c)
		}
	}
	m.clicks = keptClicks
	for i, l := range m.panLinks {
		if l.ID == id {
			m.panLinks = append(m.panLinks[:i], m.panLinks[i+1:]...)
			break
		}
	}
	return nil
}

func (m *Memory) CreateBanner(_ context.Context, b NewBanner) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextBanner++
	m.banners = append(m.banners, Banner{
		ID: m.nextBanner, Image: b.Image, Title: b.Title, AppID: b.AppID, URL: b.URL,
		SortOrder: b.SortOrder, IsActive: b.IsActive, CreatedAt: nowString(),
	})
	return m.nextBanner, nil
}

func (m *Memory) UpdateBanner(_ context.Context, id int64, u BannerUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.banners {
		if m.banners[i].ID != id {
			continue
		}
		b := &m.banners[i]
		if u.Image != nil {
			b.Image = *u.Image
		}
		if u.Title != nil {
			b.Title = *u.Title
		}
		if u.SetApp {
			b.AppID = u.AppID
		}
		if u.URL != nil {
			b.URL = *u.URL
		}
		if u.SortOrder != nil {
			b.SortOrder = *u.SortOrder
		}
		if u.IsActive != nil {
			b.IsActive = *u.IsActive
		}
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteBanner(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, b := range m.banners {
		if b.ID == id {
			m.banners = append(m.banners[:i], m.banners[i+1:]...)
			break
		}
	}
	return nil
}

func (m *Memory) ContributorQQExists(_ context.Context, qq string, excludeID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.contributors {
		if c.QQ == qq && c.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) CreateContributor(_ context.Context, c NewContributor) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextContributor++
	m.contributors = append(m.contributors, Contributor{
		ID: m.nextContributor, QQ: c.QQ, Name: c.Name, Bio: c.Bio,
		SortOrder: c.SortOrder, AppNames: []string{},
	})
	return m.nextContributor, nil
}

func (m *Memory) UpdateContributor(_ context.Context, id int64, u ContributorUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.contributors {
		if m.contributors[i].ID != id {
			continue
		}
		if u.Name != nil {
			m.contributors[i].Name = *u.Name
		}
		if u.Bio != nil {
			m.contributors[i].Bio = *u.Bio
		}
		if u.SortOrder != nil {
			m.contributors[i].SortOrder = *u.SortOrder
		}
		return nil
	}
	return ErrNotFound
}

func (m *Memory) DeleteContributor(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	qq := ""
	found := false
	for _, c := range m.contributors {
		if c.ID == id {
			qq, found = c.QQ, true
			break
		}
	}
	if !found {
		return nil
	}
	for i := range m.apps {
		if m.apps[i].ContributorQQ == qq {
			m.apps[i].ContributorQQ = ""
		}
	}
	for i, c := range m.contributors {
		if c.ID == id {
			m.contributors = append(m.contributors[:i], m.contributors[i+1:]...)
			break
		}
	}
	return nil
}
