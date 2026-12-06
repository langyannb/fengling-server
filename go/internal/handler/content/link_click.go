package contenthandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) linkClick(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	link, err := a.store.ClickLink(c.R.Context(), id, c.IP,
		c.R.Header.Get("User-Agent"), c.R.Header.Get("Referer"))
	if err == store.ErrNotFound {
		return httpapi.BadRequest("链接不存在")
	}
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]string{"url": link.URL, "password": link.Password})
	return nil
}
