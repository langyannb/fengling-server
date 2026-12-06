package contentwritehandler

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

var panTypes = map[string]bool{"uc": true, "quark": true, "baidu": true, "ali": true, "other": true}

func validLinkURL(v string) bool { return v != "" && isHTTPURL(v) }

func (a *api) linkCreate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	appID := int64(c.Int("app_id", 0))
	ok, err := a.store.AppExists(ctx, appID)
	if err != nil {
		return internal(c, err)
	}
	if appID <= 0 || !ok {
		return httpapi.BadRequest("软件不存在")
	}
	panType := strings.TrimSpace(c.String("pan_type", "uc"))
	if !panTypes[panType] {
		return httpapi.BadRequest("网盘类型不合法")
	}
	url := strings.TrimSpace(c.String("url", ""))
	if url == "" {
		return httpapi.BadRequest("链接地址不能为空")
	}
	if !validLinkURL(url) {
		return httpapi.BadRequest("链接地址格式不正确")
	}
	label := strings.TrimSpace(c.String("label", "UC网盘"))
	if utf8.RuneCountInString(label) > 50 {
		return httpapi.BadRequest("链接名称不能超过 50 个字")
	}
	password := c.String("password", "")
	if utf8.RuneCountInString(password) > 50 {
		return httpapi.BadRequest("提取码不能超过 50 个字")
	}
	id, err := a.store.CreateLink(ctx, store.NewLink{
		AppID: appID, PanType: panType, Label: label, URL: url, Password: password,
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) linkUpdate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	u := store.LinkUpdate{}
	if c.Has("pan_type") {
		v := strings.TrimSpace(c.String("pan_type", ""))
		if !panTypes[v] {
			return httpapi.BadRequest("网盘类型不合法")
		}
		u.PanType = &v
	}
	if c.Has("label") {
		v := strings.TrimSpace(c.String("label", ""))
		if utf8.RuneCountInString(v) > 50 {
			return httpapi.BadRequest("链接名称不能超过 50 个字")
		}
		u.Label = &v
	}
	if c.Has("url") {
		v := strings.TrimSpace(c.String("url", ""))
		if v == "" {
			return httpapi.BadRequest("链接地址不能为空")
		}
		if !validLinkURL(v) {
			return httpapi.BadRequest("链接地址格式不正确")
		}
		u.URL = &v
	}
	if c.Has("password") {
		v := c.String("password", "")
		if utf8.RuneCountInString(v) > 50 {
			return httpapi.BadRequest("提取码不能超过 50 个字")
		}
		u.Password = &v
	}
	if c.Has("sort_order") {
		v := int64(c.Int("sort_order", 0))
		u.SortOrder = &v
	}
	if u.PanType == nil && u.Label == nil && u.URL == nil && u.Password == nil && u.SortOrder == nil {
		return httpapi.BadRequest("没有要更新的字段")
	}
	if err := a.store.UpdateLink(ctx, id, u); err != nil && !errors.Is(err, store.ErrNotFound) {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) linkDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.store.DeleteLink(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
