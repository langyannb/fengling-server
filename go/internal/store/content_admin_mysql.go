package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var _ ContentAdminStore = (*MySQL)(nil)

func (m *MySQL) CategoryExists(ctx context.Context, id int64) (bool, error) {
	return m.exists(ctx, "SELECT 1 FROM categories WHERE id = ? LIMIT 1", id)
}

func (m *MySQL) CategoryNameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM categories WHERE name = ? AND id <> ? LIMIT 1", name, excludeID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) CreateCategory(ctx context.Context, c NewCategory) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT INTO categories (parent_id, name, color, icon, sort_order) VALUES (?, ?, ?, ?, ?)",
		c.ParentID, c.Name, c.Color, c.Icon, c.SortOrder)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateCategory(ctx context.Context, id int64, u CategoryUpdate) error {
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
	if u.Color != nil {
		add("color", *u.Color)
	}
	if u.Icon != nil {
		add("icon", *u.Icon)
	}
	if u.ParentID != nil {
		add("parent_id", *u.ParentID)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE categories SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteCategory(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE categories SET parent_id = 0 WHERE parent_id = ?", id); err != nil {
		return err
	}
	// PHP leaves apps pointing at the deleted category. Null it instead so
	// category_id cannot reference a missing row.
	if _, err := tx.ExecContext(ctx, "UPDATE apps SET category_id = NULL WHERE category_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM categories WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) AppExists(ctx context.Context, id int64) (bool, error) {
	return m.exists(ctx, "SELECT 1 FROM apps WHERE id = ? LIMIT 1", id)
}

func (m *MySQL) CreateApp(ctx context.Context, a NewApp) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO apps (category_id, name, icon, version, description, screenshots, contributor_qq,
		   package_name, rating, sort_order, pack_id, is_top, is_featured, is_active, release_date, new_until)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullableInt(a.CategoryID), a.Name, a.Icon, a.Version, a.Description, a.Screenshots,
		a.ContributorQQ, a.PackageName, a.Rating, a.SortOrder, nullableInt(a.PackID),
		a.IsTop, a.IsFeatured, a.IsActive, nullableStringPtr(a.ReleaseDate), nullableStringPtr(a.NewUntil))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func nullableInt(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableStringPtr(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

func (m *MySQL) UpdateApp(ctx context.Context, id int64, u AppUpdate) error {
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
	if u.SetCategory {
		add("category_id", nullableInt(u.CategoryID))
	}
	if u.Icon != nil {
		add("icon", *u.Icon)
	}
	if u.Version != nil {
		add("version", *u.Version)
	}
	if u.Description != nil {
		add("description", *u.Description)
	}
	if u.Screenshots != nil {
		add("screenshots", *u.Screenshots)
	}
	if u.PackageName != nil {
		add("package_name", *u.PackageName)
	}
	if u.Rating != nil {
		add("rating", *u.Rating)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if u.IsActive != nil {
		add("is_active", *u.IsActive)
	}
	if u.SetPack {
		add("pack_id", nullableInt(u.PackID))
	}
	if u.IsTop != nil {
		add("is_top", *u.IsTop)
	}
	if u.IsFeatured != nil {
		add("is_featured", *u.IsFeatured)
	}
	if u.ContributorQQ != nil {
		add("contributor_qq", *u.ContributorQQ)
	}
	if u.SetRelease {
		add("release_date", nullableStringPtr(u.ReleaseDate))
	}
	if u.SetNewUntil {
		add("new_until", nullableStringPtr(u.NewUntil))
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE apps SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteApp(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM clicks WHERE link_id IN (SELECT id FROM pan_links WHERE app_id = ?)", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM pan_links WHERE app_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE apps SET pack_id = NULL WHERE pack_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE banners SET app_id = NULL WHERE app_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM apps WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) CreateLink(ctx context.Context, l NewLink) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT INTO pan_links (app_id, pan_type, label, url, password, sort_order, is_active) VALUES (?, ?, ?, ?, ?, 0, 1)",
		l.AppID, l.PanType, l.Label, l.URL, l.Password)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateLink(ctx context.Context, id int64, u LinkUpdate) error {
	var (
		sets []string
		args []any
	)
	add := func(col string, v any) {
		sets = append(sets, col+" = ?")
		args = append(args, v)
	}
	if u.PanType != nil {
		add("pan_type", *u.PanType)
	}
	if u.Label != nil {
		add("label", *u.Label)
	}
	if u.URL != nil {
		add("url", *u.URL)
	}
	if u.Password != nil {
		add("password", *u.Password)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE pan_links SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteLink(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM clicks WHERE link_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM pan_links WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) CreateBanner(ctx context.Context, b NewBanner) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT INTO banners (image, title, app_id, url, sort_order, is_active) VALUES (?, ?, ?, ?, ?, ?)",
		b.Image, b.Title, nullableInt(b.AppID), b.URL, b.SortOrder, b.IsActive)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateBanner(ctx context.Context, id int64, u BannerUpdate) error {
	var (
		sets []string
		args []any
	)
	add := func(col string, v any) {
		sets = append(sets, col+" = ?")
		args = append(args, v)
	}
	if u.Image != nil {
		add("image", *u.Image)
	}
	if u.Title != nil {
		add("title", *u.Title)
	}
	if u.SetApp {
		add("app_id", nullableInt(u.AppID))
	}
	if u.URL != nil {
		add("url", *u.URL)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if u.IsActive != nil {
		add("is_active", *u.IsActive)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE banners SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteBanner(ctx context.Context, id int64) error {
	_, err := m.db.ExecContext(ctx, "DELETE FROM banners WHERE id = ?", id)
	return err
}

func (m *MySQL) ContributorQQExists(ctx context.Context, qq string, excludeID int64) (bool, error) {
	var one int
	err := m.db.QueryRowContext(ctx,
		"SELECT 1 FROM contributors WHERE qq = ? AND id <> ? LIMIT 1", qq, excludeID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (m *MySQL) CreateContributor(ctx context.Context, c NewContributor) (int64, error) {
	res, err := m.db.ExecContext(ctx,
		"INSERT INTO contributors (qq, name, bio, sort_order) VALUES (?, ?, ?, ?)",
		c.QQ, c.Name, c.Bio, c.SortOrder)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) UpdateContributor(ctx context.Context, id int64, u ContributorUpdate) error {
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
	if u.Bio != nil {
		add("bio", *u.Bio)
	}
	if u.SortOrder != nil {
		add("sort_order", *u.SortOrder)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := m.db.ExecContext(ctx, "UPDATE contributors SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

func (m *MySQL) DeleteContributor(ctx context.Context, id int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var qq string
	err = tx.QueryRowContext(ctx, "SELECT qq FROM contributors WHERE id = ?", id).Scan(&qq)
	if errors.Is(err, sql.ErrNoRows) {
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	// Do not leave apps.contributor_qq pointing at a deleted contributor.
	if _, err := tx.ExecContext(ctx, "UPDATE apps SET contributor_qq = '' WHERE contributor_qq = ?", qq); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM contributors WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}
