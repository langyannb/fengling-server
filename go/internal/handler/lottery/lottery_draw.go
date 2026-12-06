package lotteryhandler

import (
	"errors"
	"fmt"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type lotteryDrawResp struct {
	DrawID          int64  `json:"draw_id"`
	PrizeID         int64  `json:"prize_id"`
	PrizeName       string `json:"prize_name"`
	CardType        string `json:"card_type"`
	Code            string `json:"code"`
	Left            int    `json:"left"`
	MyTodayLeft     int    `json:"my_today_left"`
	MyWeekLeft      int    `json:"my_week_left"`
	DailyTotalLeft  int    `json:"daily_total_left"`
	CooldownSeconds int    `json:"cooldown_seconds"`
	CooldownLeft    int    `json:"cooldown_left"`
}

func limitMessage(kind string) *httpapi.APIError {
	switch kind {
	case "total":
		return httpapi.BadRequest("今天的奖品已经发完了, 明天再来")
	case "daily":
		return httpapi.BadRequest("今天的抽奖次数已用完, 明天再来")
	case "week":
		return httpapi.BadRequest("本周的抽奖次数已用完, 下周再来")
	default:
		return httpapi.BadRequest("你的抽奖次数已用完")
	}
}

func (a *api) draw(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	now := time.Now()
	cfg, err := loadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	if cfg.Enabled != 1 {
		return httpapi.BadRequest("抽奖活动已关闭")
	}
	switch dateRangeState(cfg, now) {
	case 1:
		return httpapi.BadRequest("抽奖活动还没开始")
	case 2:
		return httpapi.BadRequest("抽奖活动已经结束")
	}
	if !windowTSOpen(cfg, now) {
		msg := "现在不在抽奖时间内"
		if ws := windowState(cfg, now); ws.NextOpenAt != "" {
			msg += ", 下次开放: " + ws.NextOpenAt
		}
		return httpapi.BadRequest(msg)
	}
	last, found, err := a.lotto.LastLotteryDrawAt(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	if cd := cooldownLeft(cfg, last, found, now); cd > 0 {
		return httpapi.BadRequest(fmt.Sprintf("抽得太快啦, 请 %d 秒后再试", cd))
	}

	u, err := a.lotto.GetLotteryUser(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	total, today, week, dayStart, dayEnd, weekStart, weekEnd, err := countsFor(ctx, a.lotto, cfg, now, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	globalCount := 0
	if cfg.DailyTotalLimit > 0 {
		globalCount, err = a.lotto.LotteryGlobalCount(ctx, tsString(dayStart), tsString(dayEnd))
		if err != nil {
			return internal(c, err)
		}
	}
	if dailyTotalLeft(cfg, globalCount) == 0 {
		return httpapi.BadRequest("今天的奖品已经发完了, 明天再来")
	}
	if dailyLeft(cfg, today) == 0 {
		return httpapi.BadRequest("今天的抽奖次数已用完, 明天再来")
	}
	if weeklyLeft(cfg, week) == 0 {
		return httpapi.BadRequest("本周的抽奖次数已用完, 下周再来")
	}
	if totalLeft(cfg, u, total, today, week) <= 0 {
		return httpapi.BadRequest("你的抽奖次数已用完")
	}

	got, err := a.lotto.DrawLottery(ctx, store.LotteryDrawRequest{
		UserID: c.User.ID, DefaultPerUser: cfg.PerUserLimit,
		DailyLimit: cfg.DailyLimit, WeekLimit: cfg.WeekLimit, DailyTotalLimit: cfg.DailyTotalLimit,
		DayStart: tsString(dayStart), DayEnd: tsString(dayEnd),
		WeekStart: tsString(weekStart), WeekEnd: tsString(weekEnd),
	})
	if errors.Is(err, store.ErrLotteryNoStock) {
		return httpapi.BadRequest(cfg.EmptyText)
	}
	var limitErr *store.LotteryLimitError
	if errors.As(err, &limitErr) {
		return limitMessage(limitErr.Kind)
	}
	if err != nil {
		return internal(c, err)
	}

	if cfg.NotifyWinner == 1 {
		if err := a.store.PushNotification(ctx, c.User.ID,
			"恭喜抽中 "+got.PrizeName,
			"你的卡密: "+got.Code+"\n(长按可复制, 也可以随时在「我的 → 消息中心」查看)",
			"lottery"); err != nil {
			c.Log.Warn("lottery notification", "request_id", c.RequestID, "user_id", c.User.ID, "error", err)
		}
	}

	after := time.Now()
	total2, today2, week2, dayStart2, dayEnd2, weekStart2, weekEnd2, err := countsFor(ctx, a.lotto, cfg, after, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	global2 := 0
	if cfg.DailyTotalLimit > 0 {
		global2, err = a.lotto.LotteryGlobalCount(ctx, tsString(dayStart2), tsString(dayEnd2))
		if err != nil {
			return internal(c, err)
		}
	}
	u2, err := a.lotto.GetLotteryUser(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	last2, found2, err := a.lotto.LastLotteryDrawAt(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	_ = weekStart2
	_ = weekEnd2

	c.OK(lotteryDrawResp{
		DrawID: got.ID, PrizeID: got.PrizeID, PrizeName: got.PrizeName,
		CardType: got.CardType, Code: got.Code,
		Left:        totalLeft(cfg, u2, total2, today2, week2),
		MyTodayLeft: dailyLeft(cfg, today2), MyWeekLeft: weeklyLeft(cfg, week2),
		DailyTotalLeft:  dailyTotalLeft(cfg, global2),
		CooldownSeconds: cfg.CooldownSeconds,
		CooldownLeft:    cooldownLeft(cfg, last2, found2, after),
	})
	return nil
}
