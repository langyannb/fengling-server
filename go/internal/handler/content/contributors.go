package contenthandler

import (
	"net/url"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) contributors(c *httpapi.Ctx) error {
	rows, err := a.store.ListContributors(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	out := make([]publicContributorResp, 0, len(rows))
	for _, r := range rows {
		qq := url.QueryEscape(r.QQ)
		out = append(out, publicContributorResp{
			ID:       r.ID,
			Avatar:   "https://q1.qlogo.cn/g?b=qq&nk=" + qq + "&s=100",
			Name:     r.Name,
			Bio:      r.Bio,
			AppNames: r.AppNames,
		})
	}
	c.OK(out)
	return nil
}
