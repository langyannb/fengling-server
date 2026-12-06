package adminhandler

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) userTagsSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := intParam(c, "user_id", 0)
	if uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	tags := normalizeTags(strParam(c, "tags", ""))
	u, err := a.store.FindUserByID(ctx, uid)
	if err != nil || u == nil {
		return httpapi.BadRequest("用户不存在")
	}
	if err := a.admin.SetUserTags(ctx, uid, tags); err != nil {
		return internal(c, err)
	}
	out := []string{}
	if tags != "" {
		out = strings.Split(tags, ",")
	}
	c.OK(map[string]any{"user_id": uid, "tags": out})
	return nil
}

func (a *api) presets(c *httpapi.Ctx) ([]string, error) {
	raw, ok, err := a.social.GetSetting(c.R.Context(), "user_tag_presets")
	if err != nil {
		return nil, err
	}
	out := []string{}
	if !ok || strings.TrimSpace(raw) == "" {
		return out, nil
	}
	if json.Unmarshal([]byte(raw), &out) != nil || out == nil {
		out = []string{}
	}
	return out, nil
}

func (a *api) tags(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	presets, err := a.presets(c)
	if err != nil {
		return internal(c, err)
	}
	rawTags, err := a.admin.AllUserTags(ctx)
	if err != nil {
		return internal(c, err)
	}
	used := []string{}
	seen := map[string]bool{}
	for _, raw := range rawTags {
		for _, t := range tagArray(raw) {
			if !seen[t] {
				seen[t] = true
				used = append(used, t)
			}
		}
	}
	c.OK(map[string]any{"presets": presets, "used": used})
	return nil
}

func (a *api) tagPresetSave(c *httpapi.Ctx) error {
	tag := strings.TrimSpace(strParam(c, "tag", ""))
	if tag == "" {
		return httpapi.BadRequest("标签不能为空")
	}
	if utf8.RuneCountInString(tag) > 10 {
		return httpapi.BadRequest("标签不能超过 10 个字")
	}
	presets, err := a.presets(c)
	if err != nil {
		return internal(c, err)
	}
	found := false
	for _, t := range presets {
		if t == tag {
			found = true
			break
		}
	}
	if !found {
		if len(presets) >= 30 {
			return httpapi.BadRequest("预设标签最多 30 个")
		}
		presets = append(presets, tag)
	}
	if err := a.admin.SetSettingValue(c.R.Context(), "user_tag_presets", marshalStringList(presets)); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"presets": presets})
	return nil
}

func (a *api) tagPresetDelete(c *httpapi.Ctx) error {
	tag := strings.TrimSpace(strParam(c, "tag", ""))
	presets, err := a.presets(c)
	if err != nil {
		return internal(c, err)
	}
	out := make([]string, 0, len(presets))
	for _, t := range presets {
		if t != tag {
			out = append(out, t)
		}
	}
	if err := a.admin.SetSettingValue(c.R.Context(), "user_tag_presets", marshalStringList(out)); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"presets": out})
	return nil
}
