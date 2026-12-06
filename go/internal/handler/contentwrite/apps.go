package contentwritehandler

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) appCreate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	name := strings.TrimSpace(c.String("name", ""))
	if name == "" {
		return httpapi.BadRequest("软件名不能为空")
	}
	if utf8.RuneCountInString(name) > 100 {
		return httpapi.BadRequest("软件名不能超过 100 个字")
	}
	categoryID, apiErr := a.optionalCategory(c)
	if apiErr != nil {
		return apiErr
	}
	packID, apiErr := a.optionalPack(c)
	if apiErr != nil {
		return apiErr
	}
	screenshots, msg := normalizeScreenshots(c.String("screenshots", ""))
	if msg != "" {
		return httpapi.BadRequest(msg)
	}
	var release *string
	if c.Has("release_date") {
		v := strings.TrimSpace(c.String("release_date", ""))
		if v != "" {
			if !validDate(v) {
				return httpapi.BadRequest("发布日期格式不正确")
			}
			release = &v
		}
	}
	var newUntil *string
	if c.Has("new_flag") {
		if c.Int("new_flag", 0) == 1 {
			v := time.Now().Add(72 * time.Hour).Format("2006-01-02 15:04:05")
			newUntil = &v
		}
	}
	isActive := int64(1)
	if c.Has("is_active") {
		isActive = flag01(c, "is_active", 1)
	}
	id, err := a.store.CreateApp(ctx, store.NewApp{
		CategoryID: categoryID, Name: name, Icon: c.String("icon", ""),
		Version: c.String("version", ""), Description: c.String("description", ""),
		Screenshots: screenshots, ContributorQQ: c.String("contributor_qq", ""),
		PackageName: c.String("package_name", ""), Rating: floatParam(c, "rating", 0),
		SortOrder: int64(c.Int("sort_order", 0)), PackID: packID,
		IsTop: flag01(c, "is_top", 0), IsFeatured: flag01(c, "is_featured", 0),
		IsActive: isActive, ReleaseDate: release, NewUntil: newUntil,
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) optionalCategory(c *httpapi.Ctx) (*int64, error) {
	if !c.Has("category_id") {
		return nil, nil
	}
	v := int64(c.Int("category_id", 0))
	if v <= 0 {
		return nil, nil
	}
	ok, err := a.store.CategoryExists(c.R.Context(), v)
	if err != nil {
		return nil, internal(c, err)
	}
	if !ok {
		return nil, httpapi.BadRequest("分类不存在")
	}
	return &v, nil
}

func (a *api) optionalPack(c *httpapi.Ctx) (*int64, error) {
	if !c.Has("pack_id") {
		return nil, nil
	}
	v := int64(c.Int("pack_id", 0))
	if v <= 0 {
		return nil, nil
	}
	ok, err := a.store.AppExists(c.R.Context(), v)
	if err != nil {
		return nil, internal(c, err)
	}
	if !ok {
		return nil, httpapi.BadRequest("整合包不存在")
	}
	return &v, nil
}

func (a *api) appUpdate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	u := store.AppUpdate{}
	if c.Has("name") {
		v := strings.TrimSpace(c.String("name", ""))
		if v == "" {
			return httpapi.BadRequest("软件名不能为空")
		}
		if utf8.RuneCountInString(v) > 100 {
			return httpapi.BadRequest("软件名不能超过 100 个字")
		}
		u.Name = &v
	}
	if c.Has("category_id") {
		v := int64(c.Int("category_id", 0))
		if v > 0 {
			ok, err := a.store.CategoryExists(ctx, v)
			if err != nil {
				return internal(c, err)
			}
			if !ok {
				return httpapi.BadRequest("分类不存在")
			}
			u.CategoryID = &v
		}
		u.SetCategory = true
	}
	if c.Has("icon") {
		v := c.String("icon", "")
		u.Icon = &v
	}
	if c.Has("version") {
		v := c.String("version", "")
		u.Version = &v
	}
	if c.Has("description") {
		v := c.String("description", "")
		u.Description = &v
	}
	if c.Has("screenshots") {
		v, msg := normalizeScreenshots(c.String("screenshots", ""))
		if msg != "" {
			return httpapi.BadRequest(msg)
		}
		u.Screenshots = &v
	}
	if c.Has("package_name") {
		v := c.String("package_name", "")
		u.PackageName = &v
	}
	if c.Has("rating") {
		v := floatParam(c, "rating", 0)
		u.Rating = &v
	}
	if c.Has("sort_order") {
		v := int64(c.Int("sort_order", 0))
		u.SortOrder = &v
	}
	if c.Has("is_active") {
		v := flag01(c, "is_active", 1)
		u.IsActive = &v
	}
	if c.Has("pack_id") {
		v := int64(c.Int("pack_id", 0))
		if v > 0 {
			ok, err := a.store.AppExists(ctx, v)
			if err != nil {
				return internal(c, err)
			}
			if !ok {
				return httpapi.BadRequest("整合包不存在")
			}
			u.PackID = &v
		} else {
			u.PackID = nil
		}
		u.SetPack = true
	}
	if c.Has("is_top") {
		v := flag01(c, "is_top", 0)
		u.IsTop = &v
	}
	if c.Has("is_featured") {
		v := flag01(c, "is_featured", 0)
		u.IsFeatured = &v
	}
	if c.Has("contributor_qq") {
		v := strings.TrimSpace(c.String("contributor_qq", ""))
		u.ContributorQQ = &v
	}
	if c.Has("release_date") {
		v := strings.TrimSpace(c.String("release_date", ""))
		u.SetRelease = true
		if v != "" {
			if !validDate(v) {
				return httpapi.BadRequest("发布日期格式不正确")
			}
			u.ReleaseDate = &v
		}
	}
	if c.Has("new_flag") {
		u.SetNewUntil = true
		if c.Int("new_flag", 0) == 1 {
			v := time.Now().Add(72 * time.Hour).Format("2006-01-02 15:04:05")
			u.NewUntil = &v
		}
	}
	if !u.SetCategory && u.Name == nil && u.Icon == nil && u.Version == nil &&
		u.Description == nil && u.Screenshots == nil && u.PackageName == nil &&
		u.Rating == nil && u.SortOrder == nil && u.IsActive == nil && !u.SetPack &&
		u.IsTop == nil && u.IsFeatured == nil && u.ContributorQQ == nil &&
		!u.SetRelease && !u.SetNewUntil {
		return httpapi.BadRequest("没有要更新的字段")
	}
	if err := a.store.UpdateApp(ctx, id, u); err != nil && !errors.Is(err, store.ErrNotFound) {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) appDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.store.DeleteApp(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
