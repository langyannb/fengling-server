package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) groups(c *httpapi.Ctx) error {
	var uid int64
	if c.User != nil {
		uid = c.User.ID
	}
	base, err := a.social.ListActiveGroups(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	views, err := a.buildGroups(c.R.Context(), base, uid)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"list": views})
	return nil
}
