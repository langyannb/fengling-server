package contentwritehandler

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

// 与 PHP normalize_apks() 和 OpenAPI 枚举保持同一份白名单。
var versionApkABIs = map[string]bool{
	"arm64-v8a":   true,
	"armeabi-v7a": true,
	"x86_64":      true,
}

var sha256Re = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

// normalizeApks 校验 version_update 的 apks。nil = 未提交或空数组，不写该字段。
func normalizeApks(c *httpapi.Ctx) ([]map[string]any, string) {
	raw, ok := c.Params.Get("apks")
	if !ok || raw == nil {
		return nil, ""
	}
	var items []any
	switch t := raw.(type) {
	case []any:
		items = t
	case string:
		if strings.TrimSpace(t) == "" {
			return nil, ""
		}
		if json.Unmarshal([]byte(t), &items) != nil {
			return nil, "安装包列表格式不正确"
		}
	default:
		return nil, "安装包列表格式不正确"
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, "安装包格式不正确"
		}
		abi := strings.TrimSpace(asString(m["abi"]))
		if !versionApkABIs[abi] {
			return nil, "安装包架构不合法"
		}
		url := strings.TrimSpace(asString(m["url"]))
		if !isHTTPURL(url) {
			return nil, "安装包地址格式不正确"
		}
		size, ok := positiveInt(m["size"])
		if !ok {
			return nil, "安装包大小不合法"
		}
		sha := strings.TrimSpace(asString(m["sha256"]))
		if sha != "" && !sha256Re.MatchString(sha) {
			return nil, "安装包 sha256 格式不正确"
		}
		apk := map[string]any{"abi": abi, "url": url, "size": size}
		if sha != "" {
			apk["sha256"] = strings.ToLower(sha)
		}
		out = append(out, apk)
	}
	if len(out) == 0 {
		return nil, ""
	}
	return out, ""
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func positiveInt(v any) (int64, bool) {
	switch t := v.(type) {
	case float64:
		if t > 0 && t == math.Trunc(t) && t <= math.MaxInt64 {
			return int64(t), true
		}
	case int:
		if t > 0 {
			return int64(t), true
		}
	case int64:
		if t > 0 {
			return t, true
		}
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		if err == nil && f > 0 && f == math.Trunc(f) && f <= math.MaxInt64 {
			return int64(f), true
		}
	}
	return 0, false
}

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
	apks, apksErr := normalizeApks(c)
	if apksErr != "" {
		return httpapi.BadRequest(apksErr)
	}
	// 旧客户端只认 url: 没填 url 时用 arm64 包兜底。
	if url == "" {
		for _, apk := range apks {
			if apk["abi"] == "arm64-v8a" {
				url = apk["url"].(string)
				break
			}
		}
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
	if len(apks) > 0 {
		cfg["apks"] = apks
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
