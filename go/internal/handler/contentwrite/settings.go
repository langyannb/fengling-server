package contentwritehandler

import (
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) versionUpdate(c *httpapi.Ctx) error {
	version := strings.TrimSpace(c.String("version", ""))
	if version == "" {
		return httpapi.BadRequest("版本号不能为空")
	}
	url := strings.TrimSpace(c.String("url", ""))
	if url != "" && !isHTTPURL(url) {
		return httpapi.BadRequest("下载地址格式不正确")
	}
	mode := strings.TrimSpace(c.String("update_mode", "internal"))
	if mode != "internal" && mode != "external" {
		return httpapi.BadRequest("更新模式不合法")
	}
	force := flag01(c, "force_update", 0)
	size := floatParam(c, "size_mb", 0)
	if size < 0 {
		return httpapi.BadRequest("文件大小不能为负数")
	}
	release := strings.TrimSpace(c.String("release_date", ""))
	if release == "" {
		release = time.Now().Format("2006-01-02")
	} else if !validDate(release) {
		return httpapi.BadRequest("发布日期格式不正确")
	}
	cfg := map[string]any{
		"version": version, "url": url, "update_log": c.String("update_log", ""),
		"update_mode": mode, "force_update": force, "size_mb": size, "release_date": release,
	}
	if err := a.store.SetSettingValue(c.R.Context(), "latest_version", settingsJSON(cfg)); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

var aboutKeys = []string{
	"qq_group", "qq_key", "qq_url", "qq_channel", "website",
	"github", "feedback", "donate", "banner_text", "banner_sub",
}

func (a *api) aboutConfigSet(c *httpapi.Ctx) error {
	cfg := map[string]any{}
	for _, k := range aboutKeys {
		cfg[k] = c.String(k, "")
	}
	if err := a.store.SetSettingValue(c.R.Context(), "about_config", settingsJSON(cfg)); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) noticeSet(c *httpapi.Ctx) error {
	cfg := map[string]any{
		"content": c.String("content", ""),
		"mode":    c.String("mode", "daily"),
		"enabled": flag01(c, "enabled", 0),
	}
	if err := a.store.SetSettingValue(c.R.Context(), "notice", settingsJSON(cfg)); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
