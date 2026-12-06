package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) aboutConfigGet(c *httpapi.Ctx) error {
	cfg := map[string]any{
		"qq_group":    "",
		"qq_key":      "",
		"qq_url":      "",
		"qq_channel":  "",
		"website":     "",
		"github":      "",
		"feedback":    "",
		"donate":      "",
		"banner_text": "风铃分享库 · 官方频道",
		"banner_sub":  "最新软件 · 更新通知 · 交流反馈",
	}
	m, _, err := a.settingJSON(c, "about_config")
	if err != nil {
		return internal(c, err)
	}
	for k, v := range m {
		cfg[k] = v
	}
	c.OK(cfg)
	return nil
}
