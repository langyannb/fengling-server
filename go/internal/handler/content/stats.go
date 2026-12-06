package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

type statsTopLinkResp struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
	Cnt   int64  `json:"cnt"`
}

type statsTopAppResp struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
	Cnt  int64  `json:"cnt"`
}

type statsResp struct {
	TotalApps      int64              `json:"total_apps"`
	TotalDownloads int64              `json:"total_downloads"`
	TotalClicks    int64              `json:"total_clicks"`
	TodayClicks    int64              `json:"today_clicks"`
	TopLinks       []statsTopLinkResp `json:"top_links"`
	TopApps        []statsTopAppResp  `json:"top_apps"`
	TopAppsToday   []statsTopAppResp  `json:"top_apps_today"`
}

func (a *api) stats(c *httpapi.Ctx) error {
	s, err := a.store.Stats(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	out := statsResp{
		TotalApps: s.TotalApps, TotalDownloads: s.TotalDownloads,
		TotalClicks: s.TotalClicks, TodayClicks: s.TodayClicks,
		TopLinks:     []statsTopLinkResp{},
		TopApps:      []statsTopAppResp{},
		TopAppsToday: []statsTopAppResp{},
	}
	for _, l := range s.TopLinks {
		out.TopLinks = append(out.TopLinks, statsTopLinkResp{ID: l.ID, Label: l.Label, Cnt: l.Cnt})
	}
	for _, a := range s.TopApps {
		out.TopApps = append(out.TopApps, statsTopAppResp{ID: a.ID, Name: a.Name, Icon: a.Icon, Cnt: a.Cnt})
	}
	for _, a := range s.TopAppsToday {
		out.TopAppsToday = append(out.TopAppsToday, statsTopAppResp{ID: a.ID, Name: a.Name, Icon: a.Icon, Cnt: a.Cnt})
	}
	c.OK(out)
	return nil
}
