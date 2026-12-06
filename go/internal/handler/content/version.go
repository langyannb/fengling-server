package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

type versionResp struct {
	Version     string   `json:"version"`
	URL         string   `json:"url"`
	UpdateLog   string   `json:"update_log"`
	UpdateMode  string   `json:"update_mode"`
	ForceUpdate *int     `json:"force_update"`
	SizeMB      *float64 `json:"size_mb"`
	ReleaseDate *string  `json:"release_date"`
}

func (a *api) version(c *httpapi.Ctx) error {
	// Without a latest_version row PHP leaves these three undefined, which the
	// contract exposes as null; the strings keep their defaults.
	out := versionResp{Version: "1.0.0", UpdateMode: "internal"}
	m, ok, err := a.settingJSON(c, "latest_version")
	if err != nil {
		return internal(c, err)
	}
	if ok {
		out.Version = jsonString(m, "version", "1.0.0")
		out.URL = jsonString(m, "url", "")
		out.UpdateLog = jsonString(m, "update_log", "")
		out.UpdateMode = jsonString(m, "update_mode", "internal")
		f := jsonInt(m, "force_update", 0)
		s := jsonFloat(m, "size_mb", 0)
		d := jsonString(m, "release_date", "")
		out.ForceUpdate, out.SizeMB, out.ReleaseDate = &f, &s, &d
	}
	c.OK(out)
	return nil
}
