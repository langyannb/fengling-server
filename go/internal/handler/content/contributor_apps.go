package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) contributorApps(c *httpapi.Ctx) error {
	rows, err := a.store.ListContributors(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	out := make([]adminContributorResp, 0, len(rows))
	for _, r := range rows {
		out = append(out, adminContributorResp{
			ID: r.ID, QQ: r.QQ, Name: r.Name, Bio: r.Bio, AppNames: r.AppNames,
		})
	}
	c.OK(out)
	return nil
}
