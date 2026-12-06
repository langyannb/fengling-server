package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

type videoConfigResp struct {
	Enabled int `json:"enabled"`
	MaxMB   int `json:"max_mb"`
}

func (a *api) videoConfig(c *httpapi.Ctx) error {
	cfg := map[string]any{
		"enabled":        1,
		"max_mb":         100,
		"total_limit_mb": 600,
		"keep_days":      0,
		"auto_clean":     1,
	}
	m, _, err := a.settingJSON(c, "video_config")
	if err != nil {
		return internal(c, err)
	}
	for k, v := range m {
		cfg[k] = v
	}
	out := videoConfigResp{
		Enabled: flag(cfg["enabled"]),
		MaxMB:   clampInt(jsonInt(cfg, "max_mb", 100), 1, 500),
	}
	c.OK(out)
	return nil
}
