// Package lotteryhandler implements lottery_info, lottery_draw and
// lottery_records.
package lotteryhandler

import (
	"context"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store store.Store
	lotto store.LotteryStore
}

func Register(r *httpapi.Registry, st store.Store) {
	ls, ok := st.(store.LotteryStore)
	if !ok {
		panic("store does not implement store.LotteryStore")
	}
	a := &api{store: st, lotto: ls}
	r.Register("lottery_info", a.info)
	r.Register("lottery_draw", a.draw)
	r.Register("lottery_records", a.records)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func countsFor(ctx context.Context, l store.LotteryStore, cfg *lotteryConfig, now time.Time, userID int64) (total, today, week int, dayStart, dayEnd, weekStart, weekEnd time.Time, err error) {
	dayStart, dayEnd = dayWindow(cfg, now)
	weekStart, weekEnd = weekWindow(cfg, now)
	total, today, week, err = l.LotteryCounts(ctx, userID, tsString(dayStart), tsString(dayEnd), tsString(weekStart), tsString(weekEnd))
	return
}

type prizeResp struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	CardType string `json:"card_type"`
	Left     int    `json:"left"`
	Weight   int    `json:"weight"`
}

type recordResp struct {
	ID        int64  `json:"id"`
	PrizeID   int64  `json:"prize_id"`
	PrizeName string `json:"prize_name"`
	CardType  string `json:"card_type"`
	Code      string `json:"code"`
	CreatedAt string `json:"created_at"`
}

func toRecordResp(r store.LotteryRecord) recordResp {
	return recordResp{
		ID: r.ID, PrizeID: r.PrizeID, PrizeName: r.PrizeName,
		CardType: r.CardType, Code: r.Code, CreatedAt: r.CreatedAt,
	}
}
