package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) banners(c *httpapi.Ctx) error {
	rows, err := a.store.ListBanners(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	out := make([]bannerResp, 0, len(rows))
	for _, r := range rows {
		out = append(out, bannerResp{
			ID: r.ID, Image: r.Image, Title: r.Title, AppID: r.AppID, URL: r.URL,
			SortOrder: r.SortOrder, IsActive: r.IsActive, CreatedAt: r.CreatedAt, AppName: r.AppName,
		})
	}
	c.OK(out)
	return nil
}
