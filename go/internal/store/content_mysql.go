package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var _ ContentStore = (*MySQL)(nil)

const categoryColumns = "id, parent_id, COALESCE(name, ''), COALESCE(color, ''), COALESCE(icon, ''), COALESCE(sort_order, 0), created_at"

func (m *MySQL) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT "+categoryColumns+" FROM categories ORDER BY parent_id ASC, sort_order ASC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.ParentID, &c.Name, &c.Color, &c.Icon, &c.SortOrder, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// release_date is DATE NULL; COALESCE keeps it a string so scanApp can target
// *string. Scanning a NULL DATE into string fails on a real server.
const appColumns = `a.id, a.category_id, COALESCE(a.name, ''), COALESCE(a.icon, ''),
	COALESCE(a.version, ''), a.description, a.screenshots, COALESCE(a.contributor_qq, ''),
	COALESCE(a.package_name, ''), COALESCE(a.download_count, 0), COALESCE(a.rating, 0),
	COALESCE(a.sort_order, 0), COALESCE(a.is_active, 0), a.created_at, a.updated_at,
	a.pack_id, COALESCE(a.is_top, 0), COALESCE(a.is_featured, 0), COALESCE(a.release_date, ''), a.new_until,
	(a.new_until IS NOT NULL AND a.new_until > NOW()), c.name, c.color`

func scanApp(row rowScanner) (*App, error) {
	var (
		a                                  App
		categoryID, packID                 sql.NullInt64
		description, screenshots, newUntil sql.NullString
		categoryName, categoryColor        sql.NullString
	)
	if err := row.Scan(&a.ID, &categoryID, &a.Name, &a.Icon, &a.Version, &description,
		&screenshots, &a.ContributorQQ, &a.PackageName, &a.DownloadCount, &a.Rating,
		&a.SortOrder, &a.IsActive, &a.CreatedAt, &a.UpdatedAt, &packID, &a.IsTop,
		&a.IsFeatured, &a.ReleaseDate, &newUntil, &a.IsNew, &categoryName, &categoryColor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if categoryID.Valid {
		v := categoryID.Int64
		a.CategoryID = &v
	}
	if packID.Valid {
		v := packID.Int64
		a.PackID = &v
	}
	if description.Valid {
		v := description.String
		a.Description = &v
	}
	if newUntil.Valid {
		v := newUntil.String
		a.NewUntil = &v
	}
	if categoryName.Valid {
		v := categoryName.String
		a.CategoryName = &v
	}
	if categoryColor.Valid {
		v := categoryColor.String
		a.CategoryColor = &v
	}
	a.Screenshots = decodeScreenshots(screenshots)
	return &a, nil
}

func decodeScreenshots(raw sql.NullString) []string {
	out := []string{}
	if raw.Valid && raw.String != "" {
		if err := json.Unmarshal([]byte(raw.String), &out); err != nil {
			out = []string{}
		}
	}
	return out
}

func (m *MySQL) ListApps(ctx context.Context, f AppFilter) ([]App, error) {
	var (
		b    strings.Builder
		args []any
	)
	b.WriteString("SELECT " + appColumns + " FROM apps a LEFT JOIN categories c ON a.category_id = c.id WHERE ")
	if f.IncludeInactive {
		b.WriteString("1 = 1")
	} else {
		b.WriteString("a.is_active = 1")
	}
	if f.PackID != nil {
		b.WriteString(" AND a.pack_id = ?")
		args = append(args, *f.PackID)
	} else if f.CategoryID > 0 {
		subIDs, err := m.subCategoryIDs(ctx, f.CategoryID)
		if err != nil {
			return nil, err
		}
		if len(subIDs) > 0 {
			ids := append(subIDs, f.CategoryID)
			b.WriteString(" AND a.category_id IN (" + placeholders(len(ids)) + ")")
			for _, id := range ids {
				args = append(args, id)
			}
		} else {
			b.WriteString(" AND a.category_id = ?")
			args = append(args, f.CategoryID)
		}
	}
	if f.Keyword != "" {
		b.WriteString(" AND a.name LIKE ?")
		args = append(args, "%"+f.Keyword+"%")
	}
	b.WriteString(" ORDER BY a.is_top DESC, (a.new_until IS NOT NULL AND a.new_until > NOW()) DESC," +
		" COALESCE(a.release_date, DATE(a.created_at)) DESC, a.id DESC")
	rows, err := m.db.QueryContext(ctx, b.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []App{}
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (m *MySQL) subCategoryIDs(ctx context.Context, parentID int64) ([]int64, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT id FROM categories WHERE parent_id = ?", parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func (m *MySQL) GetAppDetail(ctx context.Context, id int64, includeInactive bool) (*AppDetail, error) {
	q := "SELECT " + appColumns + " FROM apps a LEFT JOIN categories c ON a.category_id = c.id WHERE a.id = ?"
	if !includeInactive {
		q += " AND a.is_active = 1"
	}
	app, err := scanApp(m.db.QueryRowContext(ctx, q, id))
	if err != nil {
		return nil, err
	}
	d := &AppDetail{App: *app}

	links, err := m.db.QueryContext(ctx,
		"SELECT id, pan_type, COALESCE(label, ''), COALESCE(url, ''), COALESCE(password, '')"+
			" FROM pan_links WHERE app_id = ? AND is_active = 1 ORDER BY sort_order ASC, id ASC", id)
	if err != nil {
		return nil, err
	}
	defer links.Close()
	for links.Next() {
		var l PanLink
		if err := links.Scan(&l.ID, &l.PanType, &l.Label, &l.URL, &l.Password); err != nil {
			return nil, err
		}
		d.PanLinks = append(d.PanLinks, l)
	}
	if err := links.Err(); err != nil {
		return nil, err
	}

	items, err := m.db.QueryContext(ctx,
		"SELECT id, name, icon, version, download_count FROM apps"+
			" WHERE pack_id = ? AND is_active = 1 ORDER BY sort_order ASC, id ASC", id)
	if err != nil {
		return nil, err
	}
	defer items.Close()
	for items.Next() {
		var it PackItem
		if err := items.Scan(&it.ID, &it.Name, &it.Icon, &it.Version, &it.DownloadCount); err != nil {
			return nil, err
		}
		d.PackItems = append(d.PackItems, it)
	}
	if err := items.Err(); err != nil {
		return nil, err
	}

	if d.PackID != nil {
		var p ParentPack
		err := m.db.QueryRowContext(ctx, "SELECT id, name, icon FROM apps WHERE id = ?", *d.PackID).
			Scan(&p.ID, &p.Name, &p.Icon)
		if errors.Is(err, sql.ErrNoRows) {
			d.ParentPack = nil
		} else if err != nil {
			return nil, err
		} else {
			d.ParentPack = &p
		}
	}
	return d, nil
}

func (m *MySQL) ListBanners(ctx context.Context) ([]Banner, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT b.id, b.image, COALESCE(b.title, ''), b.app_id, COALESCE(b.url, ''),"+
			" COALESCE(b.sort_order, 0), COALESCE(b.is_active, 0), b.created_at, a.name"+
			" FROM banners b LEFT JOIN apps a ON b.app_id = a.id"+
			" WHERE b.is_active = 1 ORDER BY b.sort_order ASC, b.id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Banner{}
	for rows.Next() {
		var (
			b       Banner
			appID   sql.NullInt64
			appName sql.NullString
		)
		if err := rows.Scan(&b.ID, &b.Image, &b.Title, &appID, &b.URL, &b.SortOrder,
			&b.IsActive, &b.CreatedAt, &appName); err != nil {
			return nil, err
		}
		if appID.Valid {
			v := appID.Int64
			b.AppID = &v
		}
		if appName.Valid {
			v := appName.String
			b.AppName = &v
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (m *MySQL) ClickLink(ctx context.Context, linkID int64, ip, userAgent, referer string) (*PanLink, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var l PanLink
	err = tx.QueryRowContext(ctx,
		"SELECT id, app_id, pan_type, COALESCE(label, ''), COALESCE(url, ''), COALESCE(password, '')"+
			" FROM pan_links WHERE id = ? AND is_active = 1", linkID).
		Scan(&l.ID, &l.AppID, &l.PanType, &l.Label, &l.URL, &l.Password)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO clicks (link_id, ip, user_agent, referer) VALUES (?, ?, ?, ?)",
		linkID, ip, truncateRunes(userAgent, 255), truncateRunes(referer, 255)); err != nil {
		return nil, err
	}
	if l.AppID > 0 {
		if _, err := tx.ExecContext(ctx,
			"UPDATE apps SET download_count = download_count + 1 WHERE id = ?", l.AppID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &l, nil
}

// truncateRunes keeps at most max characters. clip_ua/clip_ref in PHP cut
// bytes; doing that in a utf8mb4 column splits a multibyte character and MySQL
// rejects the insert with Error 1366 under strict mode.
func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func (m *MySQL) GetSetting(ctx context.Context, key string) (string, bool, error) {
	var value sql.NullString
	err := m.db.QueryRowContext(ctx, "SELECT `value` FROM settings WHERE `key` = ? LIMIT 1", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value.String, true, nil
}

func (m *MySQL) ListContributors(ctx context.Context) ([]Contributor, error) {
	rows, err := m.db.QueryContext(ctx,
		"SELECT c.id, COALESCE(c.qq, ''), COALESCE(c.name, ''), COALESCE(c.bio, ''), a.name"+
			" FROM contributors c LEFT JOIN apps a ON a.contributor_qq = c.qq AND a.is_active = 1"+
			" ORDER BY c.sort_order ASC, c.id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var (
		order []string
		byQQ  = map[string]*Contributor{}
	)
	for rows.Next() {
		var (
			id      int64
			qq      string
			name    string
			bio     string
			appName sql.NullString
		)
		if err := rows.Scan(&id, &qq, &name, &bio, &appName); err != nil {
			return nil, err
		}
		qq = strings.TrimSpace(qq)
		if qq == "" {
			continue
		}
		c, ok := byQQ[qq]
		if !ok {
			c = &Contributor{ID: id, QQ: qq, Name: name, Bio: bio, AppNames: []string{}}
			byQQ[qq] = c
			order = append(order, qq)
		}
		if appName.Valid {
			c.AppNames = append(c.AppNames, appName.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]Contributor, 0, len(order))
	for _, qq := range order {
		out = append(out, *byQQ[qq])
	}
	return out, nil
}

func (m *MySQL) InsertCrashReport(ctx context.Context, r CrashReport) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT INTO crash_reports (device, android_version, app_version, stack, ip) VALUES (?, ?, ?, ?, ?)",
		r.Device, r.AndroidVersion, r.AppVersion, r.Stack, r.IP)
	return err
}

func (m *MySQL) InsertHarmReport(ctx context.Context, r HarmReport) error {
	_, err := m.db.ExecContext(ctx,
		"INSERT INTO harm_reports (app_id, app_name, content, contact, ip) VALUES (?, ?, ?, ?, ?)",
		r.AppID, r.AppName, r.Content, r.Contact, r.IP)
	return err
}

func (m *MySQL) CountHarmReports(ctx context.Context, ip string, appID *int64, since time.Time) (int, error) {
	q := "SELECT COUNT(*) FROM harm_reports WHERE ip = ? AND created_at > FROM_UNIXTIME(?)"
	args := []any{ip, since.Unix()}
	if appID != nil {
		q += " AND app_id = ?"
		args = append(args, *appID)
	}
	var n int
	err := m.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}

func (m *MySQL) Stats(ctx context.Context) (*Stats, error) {
	s := &Stats{TopLinks: []StatsTopLink{}, TopApps: []StatsTopApp{}, TopAppsToday: []StatsTopApp{}}
	counts := []struct {
		q   string
		dst *int64
	}{
		{"SELECT COUNT(*) FROM apps", &s.TotalApps},
		{"SELECT COALESCE(SUM(download_count), 0) FROM apps", &s.TotalDownloads},
		{"SELECT COUNT(*) FROM clicks", &s.TotalClicks},
		{"SELECT COUNT(*) FROM clicks WHERE created_at >= CURDATE()", &s.TodayClicks},
	}
	for _, c := range counts {
		if err := m.db.QueryRowContext(ctx, c.q).Scan(c.dst); err != nil {
			return nil, err
		}
	}

	links, err := m.db.QueryContext(ctx,
		"SELECT l.id, COALESCE(l.label, ''), COUNT(c.id) AS cnt FROM clicks c"+
			" JOIN pan_links l ON c.link_id = l.id GROUP BY l.id, l.label ORDER BY cnt DESC LIMIT 10")
	if err != nil {
		return nil, err
	}
	defer links.Close()
	for links.Next() {
		var t StatsTopLink
		if err := links.Scan(&t.ID, &t.Label, &t.Cnt); err != nil {
			return nil, err
		}
		s.TopLinks = append(s.TopLinks, t)
	}
	if err := links.Err(); err != nil {
		return nil, err
	}

	apps, err := m.db.QueryContext(ctx,
		"SELECT a.id, a.name, a.icon, COUNT(c.id) AS cnt FROM clicks c"+
			" JOIN pan_links l ON c.link_id = l.id JOIN apps a ON l.app_id = a.id"+
			" GROUP BY a.id, a.name, a.icon ORDER BY cnt DESC LIMIT 10")
	if err != nil {
		return nil, err
	}
	defer apps.Close()
	for apps.Next() {
		var t StatsTopApp
		if err := apps.Scan(&t.ID, &t.Name, &t.Icon, &t.Cnt); err != nil {
			return nil, err
		}
		s.TopApps = append(s.TopApps, t)
	}
	if err := apps.Err(); err != nil {
		return nil, err
	}

	today, err := m.db.QueryContext(ctx,
		"SELECT a.id, a.name, a.icon, COUNT(c.id) AS cnt FROM clicks c"+
			" JOIN pan_links l ON c.link_id = l.id JOIN apps a ON l.app_id = a.id"+
			" WHERE c.created_at >= CURDATE() GROUP BY a.id, a.name, a.icon ORDER BY cnt DESC LIMIT 10")
	if err != nil {
		return nil, err
	}
	defer today.Close()
	for today.Next() {
		var t StatsTopApp
		if err := today.Scan(&t.ID, &t.Name, &t.Icon, &t.Cnt); err != nil {
			return nil, err
		}
		s.TopAppsToday = append(s.TopAppsToday, t)
	}
	return s, today.Err()
}
