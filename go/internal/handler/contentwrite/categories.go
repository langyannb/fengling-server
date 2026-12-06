package contentwritehandler

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) categoryCreate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	name := strings.TrimSpace(c.String("name", ""))
	if name == "" {
		return httpapi.BadRequest("分类名不能为空")
	}
	if utf8.RuneCountInString(name) > 50 {
		return httpapi.BadRequest("分类名不能超过 50 个字")
	}
	parentID := int64(c.Int("parent_id", 0))
	if parentID > 0 {
		ok, err := a.store.CategoryExists(ctx, parentID)
		if err != nil {
			return internal(c, err)
		}
		if !ok {
			return httpapi.BadRequest("父分类不存在")
		}
	}
	exists, err := a.store.CategoryNameExists(ctx, name, 0)
	if err != nil {
		return internal(c, err)
	}
	if exists {
		return httpapi.BadRequest("分类名已存在")
	}
	id, err := a.store.CreateCategory(ctx, store.NewCategory{
		Name: name, Color: c.String("color", "#4C6FFF"), Icon: c.String("icon", ""),
		ParentID: parentID, SortOrder: int64(c.Int("sort_order", 0)),
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) categoryUpdate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	u := store.CategoryUpdate{}
	if c.Has("name") {
		v := strings.TrimSpace(c.String("name", ""))
		if v == "" {
			return httpapi.BadRequest("分类名不能为空")
		}
		if utf8.RuneCountInString(v) > 50 {
			return httpapi.BadRequest("分类名不能超过 50 个字")
		}
		exists, err := a.store.CategoryNameExists(ctx, v, id)
		if err != nil {
			return internal(c, err)
		}
		if exists {
			return httpapi.BadRequest("分类名已存在")
		}
		u.Name = &v
	}
	if c.Has("parent_id") {
		v := int64(c.Int("parent_id", 0))
		if v == id {
			return httpapi.BadRequest("父分类不能是自己")
		}
		if v > 0 {
			ok, err := a.store.CategoryExists(ctx, v)
			if err != nil {
				return internal(c, err)
			}
			if !ok {
				return httpapi.BadRequest("父分类不存在")
			}
		}
		u.ParentID = &v
	}
	if c.Has("color") {
		v := c.String("color", "")
		u.Color = &v
	}
	if c.Has("icon") {
		v := c.String("icon", "")
		u.Icon = &v
	}
	if c.Has("sort_order") {
		v := int64(c.Int("sort_order", 0))
		u.SortOrder = &v
	}
	if u.Name == nil && u.ParentID == nil && u.Color == nil && u.Icon == nil && u.SortOrder == nil {
		return httpapi.BadRequest("没有要更新的字段")
	}
	if err := a.store.UpdateCategory(ctx, id, u); err != nil && !errors.Is(err, store.ErrNotFound) {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) categoryDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.store.DeleteCategory(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
