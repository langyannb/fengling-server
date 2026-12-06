package contenthandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) crashReport(c *httpapi.Ctx) error {
	stack := truncateRunes(c.String("stack", ""), 20000)
	if stack == "" {
		return httpapi.NewError(400, "stack 为空")
	}
	err := a.store.InsertCrashReport(c.R.Context(), store.CrashReport{
		Device:         truncateRunes(c.String("device", ""), 100),
		AndroidVersion: truncateRunes(c.String("android_version", ""), 30),
		AppVersion:     truncateRunes(c.String("app_version", ""), 30),
		Stack:          stack,
		IP:             c.IP,
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
