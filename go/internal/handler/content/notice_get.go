package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

type noticeResp struct {
	Content string `json:"content"`
	Mode    string `json:"mode"`
	Enabled int    `json:"enabled"`
}

func (a *api) noticeGet(c *httpapi.Ctx) error {
	out := noticeResp{Content: "", Mode: "daily", Enabled: 0}
	m, _, err := a.settingJSON(c, "notice")
	if err != nil {
		return internal(c, err)
	}
	out.Content = jsonString(m, "content", "")
	out.Mode = jsonString(m, "mode", "daily")
	out.Enabled = jsonInt(m, "enabled", 0)
	c.OK(out)
	return nil
}
