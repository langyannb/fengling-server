package contenthandler

import (
	"errors"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) appDetail(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	includeInactive := c.Int("include_inactive", 0) == 1 && isAdmin(c)
	detail, err := a.store.GetAppDetail(c.R.Context(), id, includeInactive)
	if errors.Is(err, store.ErrNotFound) {
		return httpapi.BadRequest("软件不存在")
	}
	if err != nil {
		return internal(c, err)
	}

	out := appDetailResp{
		appBaseResp: toAppBase(detail.App, isAdmin(c)),
		PanLinks:    []panLinkResp{},
		PackItems:   []packItemResp{},
	}
	for _, l := range detail.PanLinks {
		out.PanLinks = append(out.PanLinks, panLinkResp{
			ID: l.ID, PanType: l.PanType, Label: l.Label, URL: l.URL, Password: l.Password,
		})
	}
	for _, it := range detail.PackItems {
		out.PackItems = append(out.PackItems, packItemResp{
			ID: it.ID, Name: it.Name, Icon: it.Icon, Version: it.Version, DownloadCount: it.DownloadCount,
		})
	}
	if detail.ParentPack != nil {
		out.ParentPack = &parentPackResp{
			ID: detail.ParentPack.ID, Name: detail.ParentPack.Name, Icon: detail.ParentPack.Icon,
		}
	}
	c.OK(out)
	return nil
}
