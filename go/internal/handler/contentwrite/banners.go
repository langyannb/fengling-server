package contentwritehandler

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) bannerAppID(c *httpapi.Ctx) (*int64, error) {
	if !c.Has("app_id") {
		return nil, nil
	}
	v := int64(c.Int("app_id", 0))
	if v <= 0 {
		return nil, nil
	}
	ok, err := a.store.AppExists(c.R.Context(), v)
	if err != nil {
		return nil, internal(c, err)
	}
	if !ok {
		return nil, httpapi.BadRequest("软件不存在")
	}
	return &v, nil
}

func (a *api) bannerCreate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	title := strings.TrimSpace(c.String("title", ""))
	if utf8.RuneCountInString(title) > 100 {
		return httpapi.BadRequest("标题不能超过 100 个字")
	}
	url := strings.TrimSpace(c.String("url", ""))
	if url != "" && !isHTTPURL(url) {
		return httpapi.BadRequest("链接地址格式不正确")
	}
	appID, apiErr := a.bannerAppID(c)
	if apiErr != nil {
		return apiErr
	}
	isActive := int64(1)
	if c.Has("is_active") {
		isActive = flag01(c, "is_active", 1)
	}
	id, err := a.store.CreateBanner(ctx, store.NewBanner{
		Image: c.String("image", ""), Title: title, AppID: appID, URL: url,
		SortOrder: int64(c.Int("sort_order", 0)), IsActive: isActive,
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) bannerUpdate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	u := store.BannerUpdate{}
	if c.Has("image") {
		v := c.String("image", "")
		u.Image = &v
	}
	if c.Has("title") {
		v := strings.TrimSpace(c.String("title", ""))
		if utf8.RuneCountInString(v) > 100 {
			return httpapi.BadRequest("标题不能超过 100 个字")
		}
		u.Title = &v
	}
	if c.Has("app_id") {
		v := int64(c.Int("app_id", 0))
		if v > 0 {
			ok, err := a.store.AppExists(ctx, v)
			if err != nil {
				return internal(c, err)
			}
			if !ok {
				return httpapi.BadRequest("软件不存在")
			}
			u.AppID = &v
		}
		u.SetApp = true
	}
	if c.Has("url") {
		v := strings.TrimSpace(c.String("url", ""))
		if v != "" && !isHTTPURL(v) {
			return httpapi.BadRequest("链接地址格式不正确")
		}
		u.URL = &v
	}
	if c.Has("sort_order") {
		v := int64(c.Int("sort_order", 0))
		u.SortOrder = &v
	}
	if c.Has("is_active") {
		v := flag01(c, "is_active", 1)
		u.IsActive = &v
	}
	if u.Image == nil && u.Title == nil && !u.SetApp && u.URL == nil && u.SortOrder == nil && u.IsActive == nil {
		return httpapi.BadRequest("没有要更新的字段")
	}
	if err := a.store.UpdateBanner(ctx, id, u); err != nil && !errors.Is(err, store.ErrNotFound) {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) bannerDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.store.DeleteBanner(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
