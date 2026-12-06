package adminhandler

import (
	"errors"
	"strings"
	"unicode/utf8"

	socialhandler "github.com/fengling/share-server/internal/handler/social"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) groups(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	base, err := a.admin.ListAllGroups(ctx)
	if err != nil {
		return internal(c, err)
	}
	views, err := socialhandler.BuildGroupViews(ctx, a.social, base, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	ids := make([]int64, 0, len(base))
	for _, g := range base {
		ids = append(ids, g.ID)
	}
	members, messages, err := a.admin.AdminGroupCounts(ctx, ids)
	if err != nil {
		return internal(c, err)
	}
	for i := range views {
		views[i].MemberCount = members[views[i].ID]
		views[i].MessageCount = messages[views[i].ID]
	}
	c.OK(map[string]any{"list": views})
	return nil
}

func (a *api) groupSave(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	if apiErr := prepareForm(c); apiErr != nil {
		return apiErr
	}
	id := intParam(c, "id", 0)
	if id > 0 {
		g, err := a.social.GetGroup(ctx, id)
		if err != nil {
			return internal(c, err)
		}
		if g == nil {
			return httpapi.BadRequest("群组不存在")
		}
	}

	iconFromFile := false
	var iconURL string
	if isMultipart(c) && c.R.MultipartForm != nil && len(c.R.MultipartForm.File["icon_file"]) > 0 {
		url, apiErr := a.processIcon(c)
		if apiErr != nil {
			return apiErr
		}
		iconURL, iconFromFile = url, true
	}

	name := strings.TrimSpace(strParam(c, "name", ""))
	desc := strings.TrimSpace(strParam(c, "description", ""))
	if id == 0 {
		if name == "" {
			return httpapi.BadRequest("群组名称不能为空")
		}
		if utf8.RuneCountInString(name) > 20 {
			return httpapi.BadRequest("群组名称不能超过 20 个字")
		}
		if utf8.RuneCountInString(desc) > 100 {
			return httpapi.BadRequest("简介不能超过 100 个字")
		}
		icon := iconURL
		if !iconFromFile {
			icon = strings.TrimSpace(strParam(c, "icon", ""))
		}
		sort := intParam(c, "sort_order", 0)
		active := int64(1)
		if intParam(c, "is_active", 1) != 1 {
			active = 0
		}
		allMuted := int64(0)
		if has(c, "all_muted") && intParam(c, "all_muted", 0) == 1 {
			allMuted = 1
		}
		notice := strings.TrimSpace(strParam(c, "notice", ""))
		exists, err := a.admin.GroupNameExists(ctx, name, 0)
		if err != nil {
			return internal(c, err)
		}
		if exists {
			return httpapi.BadRequest("已存在同名群组")
		}
		newID, err := a.admin.CreateGroup(ctx, store.NewGroup{
			Name: name, Icon: icon, Description: desc, SortOrder: sort,
			IsActive: active, AllMuted: allMuted, Notice: notice,
		})
		if err != nil {
			return internal(c, err)
		}
		c.OK(map[string]any{"id": newID})
		return nil
	}

	// Update: write only fields the caller actually submitted.
	u := store.AdminGroupUpdate{}
	if iconFromFile {
		u.Icon = &iconURL
	} else if has(c, "icon") {
		v := strings.TrimSpace(strParam(c, "icon", ""))
		u.Icon = &v
	}
	if has(c, "name") {
		if name == "" {
			return httpapi.BadRequest("群组名称不能为空")
		}
		if utf8.RuneCountInString(name) > 20 {
			return httpapi.BadRequest("群组名称不能超过 20 个字")
		}
		u.Name = &name
	}
	if has(c, "description") {
		if utf8.RuneCountInString(desc) > 100 {
			return httpapi.BadRequest("简介不能超过 100 个字")
		}
		u.Description = &desc
	}
	if has(c, "sort_order") {
		v := intParam(c, "sort_order", 0)
		u.SortOrder = &v
	}
	if has(c, "is_active") {
		v := int64(0)
		if intParam(c, "is_active", 1) == 1 {
			v = 1
		}
		u.IsActive = &v
	}
	if has(c, "all_muted") {
		v := int64(0)
		if intParam(c, "all_muted", 0) == 1 {
			v = 1
		}
		u.AllMuted = &v
	}
	if has(c, "notice") {
		v := strings.TrimSpace(strParam(c, "notice", ""))
		u.Notice = &v
	}
	if u.Name != nil {
		exists, err := a.admin.GroupNameExists(ctx, *u.Name, id)
		if err != nil {
			return internal(c, err)
		}
		if exists {
			return httpapi.BadRequest("已存在同名群组")
		}
	}
	if err := a.admin.UpdateGroup(ctx, id, u); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return httpapi.BadRequest("群组不存在")
		}
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) groupDelete(c *httpapi.Ctx) error {
	id := intParam(c, "id", 0)
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.admin.DeleteGroup(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true})
	return nil
}
