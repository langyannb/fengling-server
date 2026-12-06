package lotteryhandler

import (
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

type lotteryInfoResp struct {
	Enabled         int                `json:"enabled"`
	Title           string             `json:"title"`
	Content         string             `json:"content"`
	PerUserLimit    int                `json:"per_user_limit"`
	MyQuota         int                `json:"my_quota"`
	MyDrawn         int                `json:"my_drawn"`
	DailyLimit      int                `json:"daily_limit"`
	MyTodayDrawn    int                `json:"my_today_drawn"`
	MyTodayLeft     int                `json:"my_today_left"`
	ServerTime      string             `json:"server_time"`
	Window          lotteryWindowState `json:"window"`
	DailyResetTime  string             `json:"daily_reset_time"`
	WeekLimit       int                `json:"week_limit"`
	MyWeekDrawn     int                `json:"my_week_drawn"`
	MyWeekLeft      int                `json:"my_week_left"`
	CooldownSeconds int                `json:"cooldown_seconds"`
	CooldownLeft    int                `json:"cooldown_left"`
	ShowPrizes      int                `json:"show_prizes"`
	ShowStock       int                `json:"show_stock"`
	DailyTotalLimit int                `json:"daily_total_limit"`
	DailyTotalLeft  int                `json:"daily_total_left"`
	SuccessText     string             `json:"success_text"`
	EmptyText       string             `json:"empty_text"`
	StartDate       string             `json:"start_date"`
	EndDate         string             `json:"end_date"`
	WindowsEnabled  int                `json:"windows_enabled"`
	Windows         []lotteryWindow    `json:"windows"`
	Prizes          []prizeResp        `json:"prizes"`
	Records         []recordResp       `json:"records"`
}

func (a *api) info(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	now := time.Now()
	cfg, err := loadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	u, err := a.lotto.GetLotteryUser(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	total, today, week, dayStart, dayEnd, _, _, err := countsFor(ctx, a.lotto, cfg, now, c.User.ID)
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
	last, found, err := a.lotto.LastLotteryDrawAt(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}

	prizes, err := a.lotto.ListLotteryPrizes(ctx)
	if err != nil {
		return internal(c, err)
	}
	prizeOut := []prizeResp{}
	if cfg.ShowPrizes == 1 {
		for _, p := range prizes {
			if p.Left <= 0 {
				continue
			}
			w := p.Weight
			if w <= 0 {
				w = 100
			}
			prizeOut = append(prizeOut, prizeResp{
				ID: p.ID, Name: p.Name, CardType: p.CardType, Left: p.Left, Weight: w,
			})
		}
	}

	records, _, err := a.lotto.ListLotteryRecords(ctx, c.User.ID, 0, 20)
	if err != nil {
		return internal(c, err)
	}
	recordOut := make([]recordResp, 0, len(records))
	for _, r := range records {
		recordOut = append(recordOut, toRecordResp(r))
	}

	c.OK(lotteryInfoResp{
		Enabled: cfg.Enabled, Title: cfg.Title, Content: cfg.Content,
		PerUserLimit: cfg.PerUserLimit,
		MyQuota:      totalLeft(cfg, u, total, today, week),
		MyDrawn:      total,
		DailyLimit:   cfg.DailyLimit, MyTodayDrawn: today,
		MyTodayLeft: dailyLeft(cfg, today),
		ServerTime:  tsString(now), Window: windowState(cfg, now),
		DailyResetTime: cfg.DailyResetTime,
		WeekLimit:      cfg.WeekLimit, MyWeekDrawn: week, MyWeekLeft: weeklyLeft(cfg, week),
		CooldownSeconds: cfg.CooldownSeconds,
		CooldownLeft:    cooldownLeft(cfg, last, found, now),
		ShowPrizes:      cfg.ShowPrizes, ShowStock: cfg.ShowStock,
		DailyTotalLimit: cfg.DailyTotalLimit, DailyTotalLeft: dailyTotalLeft(cfg, globalCount),
		SuccessText: cfg.SuccessText, EmptyText: cfg.EmptyText,
		StartDate: cfg.StartDate, EndDate: cfg.EndDate,
		WindowsEnabled: cfg.WindowsEnabled, Windows: cfg.Windows,
		Prizes: prizeOut, Records: recordOut,
	})
	return nil
}
