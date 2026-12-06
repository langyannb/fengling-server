// Package adminvideohandler implements the four admin video actions: config
// get/set, usage and cleanup.
package adminvideohandler

import (
	"context"
	"encoding/json"
	"math"
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

type settingsStore interface {
	GetSetting(ctx context.Context, key string) (string, bool, error)
	SetSettingValue(ctx context.Context, key, value string) error
}

type api struct {
	store    store.AdminContentStore
	settings settingsStore
	s3       *s3.Client
}

func Register(r *httpapi.Registry, st store.Store, client *s3.Client) {
	cs, ok := st.(store.AdminContentStore)
	if !ok {
		panic("store does not implement store.AdminContentStore")
	}
	ss, ok := st.(settingsStore)
	if !ok {
		panic("store does not implement settingsStore")
	}
	a := &api{store: cs, settings: ss, s3: client}
	r.Register("admin_video_config_get", a.configGet)
	r.Register("admin_video_config_set", a.configSet)
	r.Register("admin_video_usage", a.usage)
	r.Register("admin_video_clean", a.clean)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("admin video error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

type videoConfig struct {
	Enabled      int `json:"enabled"`
	MaxMB        int `json:"max_mb"`
	TotalLimitMB int `json:"total_limit_mb"`
	KeepDays     int `json:"keep_days"`
	AutoClean    int `json:"auto_clean"`
}

func defaultVideoConfig() videoConfig {
	return videoConfig{Enabled: 1, MaxMB: 100, TotalLimitMB: 600, KeepDays: 0, AutoClean: 1}
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func flag(v int) int {
	if v != 0 {
		return 1
	}
	return 0
}

func (a *api) loadConfig(ctx context.Context) (videoConfig, error) {
	cfg := defaultVideoConfig()
	raw, _, err := a.settings.GetSetting(ctx, "video_config")
	if err != nil {
		return cfg, err
	}
	if strings.TrimSpace(raw) != "" {
		var m videoConfig
		if json.Unmarshal([]byte(raw), &m) == nil {
			// Only overwrite fields that were present; a zero value is valid.
			var probe map[string]any
			_ = json.Unmarshal([]byte(raw), &probe)
			if _, ok := probe["enabled"]; ok {
				cfg.Enabled = m.Enabled
			}
			if _, ok := probe["max_mb"]; ok {
				cfg.MaxMB = m.MaxMB
			}
			if _, ok := probe["total_limit_mb"]; ok {
				cfg.TotalLimitMB = m.TotalLimitMB
			}
			if _, ok := probe["keep_days"]; ok {
				cfg.KeepDays = m.KeepDays
			}
			if _, ok := probe["auto_clean"]; ok {
				cfg.AutoClean = m.AutoClean
			}
		}
	}
	cfg.Enabled = flag(cfg.Enabled)
	cfg.AutoClean = flag(cfg.AutoClean)
	cfg.MaxMB = clamp(cfg.MaxMB, 1, 500)
	cfg.TotalLimitMB = clamp(cfg.TotalLimitMB, 100, 100000)
	cfg.KeepDays = clamp(cfg.KeepDays, 0, 3650)
	return cfg, nil
}

func (a *api) saveConfig(ctx context.Context, cfg videoConfig) error {
	blob, _ := json.Marshal(cfg)
	return a.settings.SetSettingValue(ctx, "video_config", string(blob))
}

// serverUploadMaxMB would come from php.ini in the PHP build; the Go server
// has no such limit, so 0 ("unlimited / unknown") is reported.
func serverUploadMaxMB() int { return 0 }

type videoUsage struct {
	Count        int    `json:"count"`
	TotalBytes   int64  `json:"total_bytes"`
	MaxSize      int64  `json:"max_size"`
	MaxSizeID    int64  `json:"max_size_id"`
	OldestAt     string `json:"oldest_at"`
	OldestID     int64  `json:"oldest_id"`
	CleanedCount int    `json:"cleaned_count"`
}

func (a *api) usageStats(ctx context.Context) (videoUsage, error) {
	rows, err := a.store.ListVideoRows(ctx)
	if err != nil {
		return videoUsage{}, err
	}
	out := videoUsage{Count: len(rows)}
	for _, r := range rows {
		out.TotalBytes += r.Size
		if r.Size > out.MaxSize {
			out.MaxSize = r.Size
			out.MaxSizeID = r.ID
		}
		if out.OldestAt == "" || r.CreatedAt < out.OldestAt {
			out.OldestAt = r.CreatedAt
			out.OldestID = r.ID
		}
	}
	out.CleanedCount, err = a.store.CountCleanedVideos(ctx)
	return out, err
}

func (a *api) configGet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cfg, err := a.loadConfig(ctx)
	if err != nil {
		return internal(c, err)
	}
	usage, err := a.usageStats(ctx)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"enabled": cfg.Enabled, "max_mb": cfg.MaxMB, "total_limit_mb": cfg.TotalLimitMB,
		"keep_days": cfg.KeepDays, "auto_clean": cfg.AutoClean,
		"usage": usage, "server_upload_max_mb": serverUploadMaxMB(),
	})
	return nil
}

func (a *api) configSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cfg, err := a.loadConfig(ctx)
	if err != nil {
		return internal(c, err)
	}
	maxMB := cfg.MaxMB
	if c.Has("max_mb") {
		maxMB = c.Int("max_mb", cfg.MaxMB)
	}
	if maxMB < 1 {
		return httpapi.BadRequest("单个视频上限不能小于 1MB")
	}
	if maxMB > 500 {
		return httpapi.BadRequest("单个视频不能超过 500MB")
	}
	if svr := serverUploadMaxMB(); svr > 0 && maxMB > svr {
		return httpapi.BadRequest("单个视频上限不能超过服务器上传上限")
	}
	total := cfg.TotalLimitMB
	if c.Has("total_limit_mb") {
		total = c.Int("total_limit_mb", cfg.TotalLimitMB)
	}
	if total < 100 {
		return httpapi.BadRequest("总容量上限不能小于 100MB")
	}
	if total > 100000 {
		return httpapi.BadRequest("总容量上限不能超过 100000MB")
	}
	if total < maxMB {
		return httpapi.BadRequest("总容量上限不能小于单个视频上限")
	}
	days := cfg.KeepDays
	if c.Has("keep_days") {
		days = c.Int("keep_days", cfg.KeepDays)
	}
	if days < 0 {
		return httpapi.BadRequest("保留天数不能为负数")
	}
	if days > 3650 {
		return httpapi.BadRequest("保留天数不能超过 3650 天")
	}
	if c.Has("enabled") {
		cfg.Enabled = flag(c.Int("enabled", cfg.Enabled))
	}
	if c.Has("auto_clean") {
		cfg.AutoClean = flag(c.Int("auto_clean", cfg.AutoClean))
	}
	cfg.MaxMB, cfg.TotalLimitMB, cfg.KeepDays = maxMB, total, days
	if err := a.saveConfig(ctx, cfg); err != nil {
		return internal(c, err)
	}
	usage, err := a.usageStats(ctx)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"enabled": cfg.Enabled, "max_mb": cfg.MaxMB, "total_limit_mb": cfg.TotalLimitMB,
		"keep_days": cfg.KeepDays, "auto_clean": cfg.AutoClean, "usage": usage,
	})
	return nil
}

func (a *api) usage(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cfg, err := a.loadConfig(ctx)
	if err != nil {
		return internal(c, err)
	}
	u, err := a.usageStats(ctx)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"count": u.Count, "total_bytes": u.TotalBytes, "max_size": u.MaxSize,
		"max_size_id": u.MaxSizeID, "oldest_at": u.OldestAt, "oldest_id": u.OldestID,
		"cleaned_count":        u.CleanedCount,
		"total_mb":             round2(float64(u.TotalBytes) / 1048576),
		"max_mb":               round2(float64(u.MaxSize) / 1048576),
		"config":               cfg,
		"server_upload_max_mb": serverUploadMaxMB(),
	})
	return nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

type cleanResult struct {
	Deleted    int    `json:"deleted"`
	FreedBytes int64  `json:"freed_bytes"`
	Visited    int    `json:"visited"`
	Skipped    string `json:"skipped"`
}

func (a *api) clean(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	mode := c.String("mode", "over_limit")
	if mode != "over_limit" && mode != "all" {
		return httpapi.BadRequest("清理模式不合法")
	}
	cfg, err := a.loadConfig(ctx)
	if err != nil {
		return internal(c, err)
	}
	rows, err := a.store.ListVideoRows(ctx)
	if err != nil {
		return internal(c, err)
	}
	res := cleanResult{Visited: len(rows)}
	total := int64(0)
	for _, r := range rows {
		total += r.Size
	}
	limit := int64(cfg.TotalLimitMB) * 1024 * 1024
	for _, r := range rows {
		if mode == "over_limit" && total <= limit {
			break
		}
		a.deleteObject(c, r.Video)
		if err := a.store.ClearVideo(ctx, r.Table, r.ID); err != nil {
			return internal(c, err)
		}
		res.Deleted++
		res.FreedBytes += r.Size
		total -= r.Size
	}
	u, err := a.usageStats(ctx)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"deleted": res.Deleted, "freed_bytes": res.FreedBytes,
		"visited": res.Visited, "skipped": res.Skipped,
		"mode": mode, "freed_mb": round2(float64(res.FreedBytes) / 1048576),
		"usage": u,
	})
	return nil
}

// deleteObject removes the S3 object when the URL belongs to this bucket.
// Failures are logged and ignored, matching PHP's @s3_delete.
func (a *api) deleteObject(c *httpapi.Ctx, rawURL string) {
	if a.s3 == nil || rawURL == "" {
		return
	}
	prefix := strings.TrimRight(a.s3.Config().PublicURL, "/") + "/"
	if !strings.HasPrefix(rawURL, prefix) {
		return
	}
	key := strings.TrimPrefix(rawURL, prefix)
	if key == "" {
		return
	}
	if err := a.s3.Delete(c.R.Context(), key); err != nil {
		c.Log.Warn("video s3 delete failed", "request_id", c.RequestID, "key", key, "error", err)
	}
}
