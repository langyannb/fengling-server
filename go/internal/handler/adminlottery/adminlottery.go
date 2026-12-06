// Package adminlotteryhandler implements the 15 admin lottery actions.
package adminlotteryhandler

import (
	"context"
	"regexp"
	"strings"
	"time"

	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store store.Store
	lotto store.LotteryStore
	admin store.LotteryAdminStore
}

func Register(r *httpapi.Registry, st store.Store) {
	ls, ok := st.(store.LotteryStore)
	if !ok {
		panic("store does not implement store.LotteryStore")
	}
	as, ok := st.(store.LotteryAdminStore)
	if !ok {
		panic("store does not implement store.LotteryAdminStore")
	}
	a := &api{store: st, lotto: ls, admin: as}
	r.Register("admin_lottery_prizes", a.prizes)
	r.Register("admin_lottery_prize_save", a.prizeSave)
	r.Register("admin_lottery_prize_delete", a.prizeDelete)
	r.Register("admin_lottery_codes", a.codes)
	r.Register("admin_lottery_codes_import", a.codesImport)
	r.Register("admin_lottery_codes_delete", a.codesDelete)
	r.Register("admin_lottery_config_get", a.configGet)
	r.Register("admin_lottery_config_set", a.configSet)
	r.Register("admin_lottery_window_preview", a.windowPreview)
	r.Register("admin_lottery_draws", a.draws)
	r.Register("admin_lottery_quota_set", a.quotaSet)
	r.Register("admin_lottery_quota_reset", a.quotaReset)
	r.Register("admin_lottery_quota_reset_all", a.quotaResetAll)
	r.Register("admin_lottery_activity_reset", a.activityReset)
	r.Register("admin_lottery_quota_all", a.quotaAll)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("admin lottery error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func paged(c *httpapi.Ctx, maxSize, defaultSize int) (page, pageSize, offset int) {
	page = c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize = c.Int("page_size", defaultSize)
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > maxSize {
		pageSize = maxSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func flagParam(c *httpapi.Ctx, key string, def int) int {
	if !c.Has(key) {
		return def
	}
	v, _ := c.Params.Get(key)
	return lotteryhandler.FlagValue(v)
}

func confirmed(c *httpapi.Ctx) bool { return c.Int("confirm", 0) == 1 }

var codeRe = regexp.MustCompile(`^[A-Za-z0-9_\-]{6,64}$`)

func (a *api) leftFor(ctx context.Context, userID int64) (total, today, week, left int, err error) {
	cfg, err := lotteryhandler.LoadConfig(ctx, a.lotto)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	u, err := a.lotto.GetLotteryUser(ctx, userID)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	now := time.Now()
	dayStart, dayEnd := lotteryhandler.DayWindowOf(cfg, now)
	weekStart, weekEnd := lotteryhandler.WeekWindowOf(cfg, now)
	total, today, week, err = a.lotto.LotteryCounts(ctx, userID,
		lotteryhandler.TS(dayStart), lotteryhandler.TS(dayEnd),
		lotteryhandler.TS(weekStart), lotteryhandler.TS(weekEnd))
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return total, today, week, lotteryhandler.LeftFor(cfg, u, total, today, week), nil
}

func trim(s string) string { return strings.TrimSpace(s) }
