package contenthandler

import (
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) harmReport(c *httpapi.Ctx) error {
	content := truncateRunes(c.String("content", ""), 500)
	if strings.TrimSpace(content) == "" {
		return httpapi.NewError(400, "请填写哪里被和谐了")
	}
	appID := int64(c.Int("app_id", 0))
	ctx := c.R.Context()

	// Same two limits as PHP: 1 per IP per 60s, then 1 per IP+app per 10min.
	n, err := a.store.CountHarmReports(ctx, c.IP, nil, time.Now().Add(-60*time.Second))
	if err != nil {
		return internal(c, err)
	}
	if n > 0 {
		return httpapi.NewError(429, "提交太频繁，请稍后再试")
	}
	n, err = a.store.CountHarmReports(ctx, c.IP, &appID, time.Now().Add(-600*time.Second))
	if err != nil {
		return internal(c, err)
	}
	if n > 0 {
		return httpapi.NewError(429, "该软件刚刚反馈过，请勿重复提交")
	}

	err = a.store.InsertHarmReport(ctx, store.HarmReport{
		AppID:   appID,
		AppName: truncateRunes(c.String("app_name", ""), 100),
		Content: content,
		Contact: truncateRunes(c.String("contact", ""), 100),
		IP:      c.IP,
	})
	if err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
