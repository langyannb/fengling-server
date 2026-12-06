package adminlotteryhandler

import (
	"errors"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func clampQuota(quota int64) int64 {
	if quota < -1 {
		return -1
	}
	return quota
}

func (a *api) quotaSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := int64(c.Int("user_id", 0))
	quota := clampQuota(int64(c.Int("quota", -1)))
	if uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if quota > 9999 {
		return httpapi.BadRequest("抽奖次数不能超过 9999")
	}
	if _, err := a.store.FindUserByID(ctx, uid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return httpapi.BadRequest("用户不存在")
		}
		return internal(c, err)
	}
	if err := a.admin.SetUserQuota(ctx, uid, quota); err != nil {
		return internal(c, err)
	}
	_, _, _, left, err := a.leftFor(ctx, uid)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"user_id": uid, "quota": quota, "left": left})
	return nil
}

func (a *api) quotaReset(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	uid := int64(c.Int("user_id", 0))
	if uid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if _, err := a.store.FindUserByID(ctx, uid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return httpapi.BadRequest("用户不存在")
		}
		return internal(c, err)
	}
	daily := c.Int("daily", 0) == 1
	if err := a.admin.ResetUserQuota(ctx, uid, daily); err != nil {
		return internal(c, err)
	}
	total, today, _, left, err := a.leftFor(ctx, uid)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"user_id": uid, "drawn": total, "today_drawn": today, "left": left})
	return nil
}

func (a *api) quotaResetAll(c *httpapi.Ctx) error {
	// Deliberate B10 safety change: bulk reset must be explicitly confirmed.
	if !confirmed(c) {
		return httpapi.BadRequest("参数错误")
	}
	daily := c.Int("daily", 0) == 1
	updated, err := a.admin.ResetAllQuotas(c.R.Context(), daily)
	if err != nil {
		return internal(c, err)
	}
	d := int64(0)
	if daily {
		d = 1
	}
	c.OK(map[string]any{"updated": updated, "daily": d})
	return nil
}

func (a *api) quotaAll(c *httpapi.Ctx) error {
	quota := clampQuota(int64(c.Int("quota", -1)))
	if quota > 9999 {
		return httpapi.BadRequest("抽奖次数不能超过 9999")
	}
	updated, err := a.admin.SetAllQuota(c.R.Context(), quota)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"updated": updated})
	return nil
}
