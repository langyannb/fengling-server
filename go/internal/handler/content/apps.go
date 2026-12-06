package contenthandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) apps(c *httpapi.Ctx) error {
	f := store.AppFilter{
		CategoryID:      int64(c.Int("category_id", 0)),
		Keyword:         c.String("keyword", ""),
		IncludeInactive: c.Int("include_inactive", 0) == 1 && isAdmin(c),
	}
	if c.Has("pack_id") {
		id := int64(c.Int("pack_id", 0))
		f.PackID = &id
	}
	rows, err := a.store.ListApps(c.R.Context(), f)
	if err != nil {
		return internal(c, err)
	}
	admin := isAdmin(c)
	out := make([]appResp, 0, len(rows))
	for _, r := range rows {
		out = append(out, appResp{
			appBaseResp:   toAppBase(r, admin),
			CategoryColor: r.CategoryColor,
		})
	}
	c.OK(out)
	return nil
}
