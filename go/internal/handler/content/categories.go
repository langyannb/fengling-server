package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) categories(c *httpapi.Ctx) error {
	rows, err := a.store.ListCategories(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	out := make([]categoryResp, 0, len(rows))
	for _, r := range rows {
		out = append(out, categoryResp{
			ID: r.ID, ParentID: r.ParentID, Name: r.Name, Color: r.Color,
			Icon: r.Icon, SortOrder: r.SortOrder, CreatedAt: r.CreatedAt,
		})
	}
	c.OK(out)
	return nil
}
