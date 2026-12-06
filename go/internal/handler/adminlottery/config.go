package adminlotteryhandler

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) configGet(c *httpapi.Ctx) error {
	cfg, err := lotteryhandler.LoadConfig(c.R.Context(), a.lotto)
	if err != nil {
		return internal(c, err)
	}
	c.OK(cfg)
	return nil
}

func validDate(v string) bool {
	if v == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func parseWindowsStrict(raw any) ([]lotteryhandler.Window, string) {
	list, ok := raw.([]any)
	if !ok {
		return nil, "抽奖时段格式不对, 应该是 HH:MM-HH:MM"
	}
	if len(list) > 10 {
		return nil, "抽奖时段最多 10 条"
	}
	out := []lotteryhandler.Window{}
	for _, item := range list {
		w, ok := item.(map[string]any)
		if !ok {
			return nil, "抽奖时段格式不对, 应该是 HH:MM-HH:MM"
		}
		start, _ := w["start"].(string)
		end, _ := w["end"].(string)
		sh, sm, ok1 := lotteryhandler.ParseHMValue(start)
		eh, em, ok2 := lotteryhandler.ParseHMValue(end)
		if !ok1 || !ok2 {
			return nil, "抽奖时段格式不对, 应该是 HH:MM-HH:MM"
		}
		if sh*60+sm == eh*60+em {
			return nil, "抽奖时段开始和结束时间不能相同"
		}
		days := []int{}
		if rawDays, ok := w["days"]; ok && rawDays != nil && rawDays != "" {
			arr, ok := rawDays.([]any)
			if !ok {
				return nil, "星期只能是 1-7"
			}
			seen := map[int]bool{}
			for _, d := range arr {
				var n int
				switch v := d.(type) {
				case float64:
					n = int(v)
				case int:
					n = v
				case string:
					parsed := 0
					for i := 0; i < len(v); i++ {
						if v[i] < '0' || v[i] > '9' {
							parsed = 0
							break
						}
						parsed = parsed*10 + int(v[i]-'0')
					}
					n = parsed
				default:
					return nil, "星期只能是 1-7"
				}
				if n < 1 || n > 7 {
					return nil, "星期只能是 1-7"
				}
				if !seen[n] {
					seen[n] = true
					days = append(days, n)
				}
			}
			sort.Ints(days)
		}
		out = append(out, lotteryhandler.Window{
			Start: lotteryhandler.NormalizeHMValue(start),
			End:   lotteryhandler.NormalizeHMValue(end),
			Days:  days,
		})
	}
	return out, ""
}

func (a *api) configSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	old, err := lotteryhandler.LoadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	cfg := *old
	if c.Has("title") {
		cfg.Title = strings.TrimSpace(c.String("title", old.Title))
	}
	if utf8.RuneCountInString(cfg.Title) > 50 {
		return httpapi.BadRequest("抽奖标题不能超过 50 个字")
	}
	if c.Has("content") {
		cfg.Content = c.String("content", old.Content)
	}
	if utf8.RuneCountInString(cfg.Content) > 2000 {
		return httpapi.BadRequest("抽奖内容不能超过 2000 个字")
	}
	if c.Has("per_user_limit") {
		cfg.PerUserLimit = c.Int("per_user_limit", old.PerUserLimit)
		if cfg.PerUserLimit < 0 {
			cfg.PerUserLimit = 0
		}
		if cfg.PerUserLimit > 9999 {
			return httpapi.BadRequest("每人抽奖次数不能超过 9999")
		}
	}
	if c.Has("daily_limit") {
		cfg.DailyLimit = c.Int("daily_limit", old.DailyLimit)
		if cfg.DailyLimit < 0 {
			cfg.DailyLimit = 0
		}
		if cfg.DailyLimit > 999 {
			return httpapi.BadRequest("每日抽奖次数不能超过 999")
		}
	}
	if c.Has("week_limit") {
		cfg.WeekLimit = c.Int("week_limit", old.WeekLimit)
		if cfg.WeekLimit < 0 {
			cfg.WeekLimit = 0
		}
		if cfg.WeekLimit > 999 {
			return httpapi.BadRequest("每周抽奖次数不能超过 999")
		}
	}
	if c.Has("cooldown_seconds") {
		cfg.CooldownSeconds = c.Int("cooldown_seconds", old.CooldownSeconds)
		if cfg.CooldownSeconds < 0 {
			cfg.CooldownSeconds = 0
		}
		if cfg.CooldownSeconds > 86400 {
			return httpapi.BadRequest("冷却时间不能超过 86400 秒")
		}
	}
	if c.Has("daily_total_limit") {
		cfg.DailyTotalLimit = c.Int("daily_total_limit", old.DailyTotalLimit)
		if cfg.DailyTotalLimit < 0 {
			cfg.DailyTotalLimit = 0
		}
		if cfg.DailyTotalLimit > 999999 {
			return httpapi.BadRequest("今天发放上限不能超过 999999")
		}
	}
	cfg.Enabled = flagParam(c, "enabled", old.Enabled)
	if c.Has("daily_reset_time") {
		if _, _, ok := lotteryhandler.ParseHMValue(c.String("daily_reset_time", "")); !ok {
			return httpapi.BadRequest("每日重置时间格式不对, 应该是 HH:MM")
		}
		cfg.DailyResetTime = lotteryhandler.NormalizeHMValue(c.String("daily_reset_time", ""))
	}
	if c.Has("success_text") {
		cfg.SuccessText = c.String("success_text", old.SuccessText)
	}
	if c.Has("empty_text") {
		cfg.EmptyText = c.String("empty_text", old.EmptyText)
	}
	if utf8.RuneCountInString(cfg.SuccessText) > 200 || utf8.RuneCountInString(cfg.EmptyText) > 200 {
		return httpapi.BadRequest("提示文案不能超过 200 个字")
	}
	cfg.ShowPrizes = flagParam(c, "show_prizes", old.ShowPrizes)
	cfg.ShowStock = flagParam(c, "show_stock", old.ShowStock)
	cfg.NotifyWinner = flagParam(c, "notify_winner", old.NotifyWinner)
	cfg.WindowsEnabled = flagParam(c, "windows_enabled", old.WindowsEnabled)
	if c.Has("start_date") {
		v := strings.TrimSpace(c.String("start_date", ""))
		if !validDate(v) {
			return httpapi.BadRequest("活动开始日期格式不对, 应该是 YYYY-MM-DD")
		}
		cfg.StartDate = v
	}
	if c.Has("end_date") {
		v := strings.TrimSpace(c.String("end_date", ""))
		if !validDate(v) {
			return httpapi.BadRequest("活动结束日期格式不对, 应该是 YYYY-MM-DD")
		}
		cfg.EndDate = v
	}
	if cfg.StartDate != "" && cfg.EndDate != "" && cfg.EndDate < cfg.StartDate {
		return httpapi.BadRequest("结束日期不能早于开始日期")
	}
	if raw, ok := c.Params.Get("windows"); ok {
		windows, msg := parseWindowsStrict(raw)
		if msg != "" {
			return httpapi.BadRequest(msg)
		}
		cfg.Windows = windows
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return internal(c, err)
	}
	if err := a.admin.SetSettingValue(ctx, "lottery_config", string(raw)); err != nil {
		return internal(c, err)
	}
	saved, err := lotteryhandler.LoadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	c.OK(saved)
	return nil
}

type windowPreviewResp struct {
	lotteryhandler.WindowState
	DailyTotalLeft  int `json:"daily_total_left"`
	DailyTotalLimit int `json:"daily_total_limit"`
}

func (a *api) windowPreview(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cfg, err := lotteryhandler.LoadConfig(ctx, a.lotto)
	if err != nil {
		return internal(c, err)
	}
	now := time.Now()
	state := lotteryhandler.WindowStateOf(cfg, now)
	count := 0
	if cfg.DailyTotalLimit > 0 {
		start, end := lotteryhandler.DayWindowOf(cfg, now)
		count, err = a.lotto.LotteryGlobalCount(ctx, lotteryhandler.TS(start), lotteryhandler.TS(end))
		if err != nil {
			return internal(c, err)
		}
	}
	c.OK(windowPreviewResp{
		WindowState:     state,
		DailyTotalLeft:  lotteryhandler.DailyTotalLeftOf(cfg, count),
		DailyTotalLimit: cfg.DailyTotalLimit,
	})
	return nil
}
