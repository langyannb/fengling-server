package contentwritehandler

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

var qqRe = regexp.MustCompile(`^\d{5,12}$`)

func (a *api) contributorCreate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	qq := strings.TrimSpace(c.String("qq", ""))
	if !qqRe.MatchString(qq) {
		return httpapi.BadRequest("QQ 号格式不正确")
	}
	name := strings.TrimSpace(c.String("name", ""))
	bio := strings.TrimSpace(c.String("bio", ""))
	if utf8.RuneCountInString(name) > 50 {
		return httpapi.BadRequest("名称不能超过 50 个字")
	}
	if utf8.RuneCountInString(bio) > 255 {
		return httpapi.BadRequest("简介不能超过 255 个字")
	}
	exists, err := a.store.ContributorQQExists(ctx, qq, 0)
	if err != nil {
		return internal(c, err)
	}
	if exists {
		return httpapi.BadRequest("该 QQ 已在投稿名单中")
	}
	id, err := a.store.CreateContributor(ctx, store.NewContributor{
		QQ: qq, Name: name, Bio: bio, SortOrder: int64(c.Int("sort_order", 0)),
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) contributorUpdate(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	u := store.ContributorUpdate{}
	if c.Has("name") {
		v := strings.TrimSpace(c.String("name", ""))
		if utf8.RuneCountInString(v) > 50 {
			return httpapi.BadRequest("名称不能超过 50 个字")
		}
		u.Name = &v
	}
	if c.Has("bio") {
		v := strings.TrimSpace(c.String("bio", ""))
		if utf8.RuneCountInString(v) > 255 {
			return httpapi.BadRequest("简介不能超过 255 个字")
		}
		u.Bio = &v
	}
	if c.Has("sort_order") {
		v := int64(c.Int("sort_order", 0))
		u.SortOrder = &v
	}
	if u.Name == nil && u.Bio == nil && u.SortOrder == nil {
		return httpapi.BadRequest("没有要更新的字段")
	}
	if err := a.store.UpdateContributor(ctx, id, u); err != nil && !errors.Is(err, store.ErrNotFound) {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) contributorDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.store.DeleteContributor(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
