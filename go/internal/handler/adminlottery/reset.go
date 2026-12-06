package adminlotteryhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) activityReset(c *httpapi.Ctx) error {
	if !confirmed(c) {
		return httpapi.BadRequest("参数错误")
	}
	mode := strings.TrimSpace(c.String("mode", "quota"))
	switch mode {
	case "quota", "daily", "activity":
	default:
		return httpapi.BadRequest("参数错误")
	}
	release := c.Int("release_codes", 1) == 1
	clearNotices := c.Int("clear_notices", 1) == 1
	res, err := a.admin.ActivityReset(c.R.Context(), mode, release, clearNotices)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"mode": res.Mode, "users": res.Users, "draws_deleted": res.DrawsDeleted,
		"codes_released": res.CodesReleased, "notices_deleted": res.NoticesDeleted,
	})
	return nil
}
