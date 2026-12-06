package lotteryhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/store"
)

type lotteryWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Days  []int  `json:"days"`
}

type lotteryConfig struct {
	Enabled         int             `json:"enabled"`
	Title           string          `json:"title"`
	Content         string          `json:"content"`
	SuccessText     string          `json:"success_text"`
	EmptyText       string          `json:"empty_text"`
	PerUserLimit    int             `json:"per_user_limit"`
	DailyLimit      int             `json:"daily_limit"`
	WeekLimit       int             `json:"week_limit"`
	DailyResetTime  string          `json:"daily_reset_time"`
	CooldownSeconds int             `json:"cooldown_seconds"`
	DailyTotalLimit int             `json:"daily_total_limit"`
	WindowsEnabled  int             `json:"windows_enabled"`
	Windows         []lotteryWindow `json:"windows"`
	StartDate       string          `json:"start_date"`
	EndDate         string          `json:"end_date"`
	ShowPrizes      int             `json:"show_prizes"`
	ShowStock       int             `json:"show_stock"`
	NotifyWinner    int             `json:"notify_winner"`
}

func defaultConfig() *lotteryConfig {
	return &lotteryConfig{
		Title: "免费抽卡密", EmptyText: "奖品已抽完, 请稍后再来", PerUserLimit: 1,
		DailyResetTime: "00:00", Windows: []lotteryWindow{}, ShowPrizes: 1,
		ShowStock: 1, NotifyWinner: 1,
	}
}

func loadConfig(ctx context.Context, l store.LotteryStore) (*lotteryConfig, error) {
	cfg := defaultConfig()
	raw, ok, err := l.GetSetting(ctx, "lottery_config")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return cfg, nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return cfg, nil
	}
	cfg.Enabled = flag(m["enabled"])
	cfg.Title = str(m, "title", cfg.Title)
	if cfg.Title == "" {
		cfg.Title = "免费抽卡密"
	}
	cfg.Content = str(m, "content", "")
	cfg.SuccessText = str(m, "success_text", "")
	cfg.EmptyText = str(m, "empty_text", "")
	if cfg.EmptyText == "" {
		cfg.EmptyText = "奖品已抽完, 请稍后再来"
	}
	cfg.PerUserLimit = clamp(intVal(m, "per_user_limit", 1), 0, 9999)
	cfg.DailyLimit = clamp(intVal(m, "daily_limit", 0), 0, 999)
	cfg.WeekLimit = clamp(intVal(m, "week_limit", 0), 0, 999)
	cfg.CooldownSeconds = clamp(intVal(m, "cooldown_seconds", 0), 0, 86400)
	cfg.DailyTotalLimit = clamp(intVal(m, "daily_total_limit", 0), 0, 999999)
	rt := str(m, "daily_reset_time", "00:00")
	if _, _, ok := parseHM(rt); !ok {
		rt = "00:00"
	}
	cfg.DailyResetTime = normalizeHM(rt)
	cfg.WindowsEnabled = flag(m["windows_enabled"])
	cfg.Windows = parseWindows(m["windows"])
	cfg.StartDate = validDate(str(m, "start_date", ""))
	cfg.EndDate = validDate(str(m, "end_date", ""))
	cfg.ShowPrizes = flagDefault(m, "show_prizes", 1)
	cfg.ShowStock = flagDefault(m, "show_stock", 1)
	cfg.NotifyWinner = flagDefault(m, "notify_winner", 1)
	return cfg, nil
}

func parseWindows(raw any) []lotteryWindow {
	out := []lotteryWindow{}
	list, ok := raw.([]any)
	if !ok {
		return out
	}
	for _, item := range list {
		w, ok := item.(map[string]any)
		if !ok {
			continue
		}
		start, end := str(w, "start", ""), str(w, "end", "")
		if _, _, ok := parseHM(start); !ok {
			continue
		}
		if _, _, ok := parseHM(end); !ok {
			continue
		}
		if normalizeHM(start) == normalizeHM(end) {
			continue
		}
		days := []int{}
		if arr, ok := w["days"].([]any); ok {
			seen := map[int]bool{}
			for _, d := range arr {
				n := intVal(map[string]any{"d": d}, "d", 0)
				if n < 1 || n > 7 || seen[n] {
					continue
				}
				seen[n] = true
				days = append(days, n)
			}
			sort.Ints(days)
		}
		out = append(out, lotteryWindow{Start: normalizeHM(start), End: normalizeHM(end), Days: days})
		if len(out) >= 10 {
			break
		}
	}
	return out
}

func str(m map[string]any, key, def string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

func intVal(m map[string]any, key string, def int) int {
	v, ok := m[key]
	if !ok {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return n
		}
	case bool:
		if t {
			return 1
		}
		return 0
	}
	return def
}

func flag(v any) int {
	switch t := v.(type) {
	case bool:
		if t {
			return 1
		}
	case float64:
		if int(t) == 1 {
			return 1
		}
	case int:
		if t == 1 {
			return 1
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "1", "true", "on", "yes":
			return 1
		}
	}
	return 0
}

func flagDefault(m map[string]any, key string, def int) int {
	if _, ok := m[key]; !ok {
		return def
	}
	return flag(m[key])
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// parseHM mirrors lottery_cfg_hm(): H:MM or HH:MM within 0-23 / 0-59.
func parseHM(v string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(v), ":")
	if len(parts) != 2 || len(parts[0]) < 1 || len(parts[0]) > 2 || len(parts[1]) < 1 || len(parts[1]) > 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func normalizeHM(v string) string {
	if h, m, ok := parseHM(v); ok {
		return fmt.Sprintf("%02d:%02d", h, m)
	}
	return "00:00"
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func validDate(v string) string {
	v = strings.TrimSpace(v)
	if dateRe.MatchString(v) {
		return v
	}
	return ""
}

func dayWindow(cfg *lotteryConfig, now time.Time) (time.Time, time.Time) {
	h, m, _ := parseHM(cfg.DailyResetTime)
	loc := now.Location()
	start := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, loc)
	if start.After(now) {
		start = start.AddDate(0, 0, -1)
	}
	return start, start.Add(24 * time.Hour)
}

func weekWindow(cfg *lotteryConfig, now time.Time) (time.Time, time.Time) {
	h, m, _ := parseHM(cfg.DailyResetTime)
	loc := now.Location()
	base := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, loc)
	if base.After(now) {
		base = base.AddDate(0, 0, -1)
	}
	dow := int(base.Weekday()) // Sunday=0
	if dow == 0 {
		dow = 7
	}
	start := base.AddDate(0, 0, -(dow - 1))
	return start, start.AddDate(0, 0, 7)
}

func tsString(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

func dateRangeState(cfg *lotteryConfig, now time.Time) int {
	today := now.Format("2006-01-02")
	if cfg.StartDate != "" && today < cfg.StartDate {
		return 1
	}
	if cfg.EndDate != "" && today > cfg.EndDate {
		return 2
	}
	return -1
}

func windowTSOpen(cfg *lotteryConfig, now time.Time) bool {
	if cfg.WindowsEnabled != 1 || len(cfg.Windows) == 0 {
		return true
	}
	cur := now.Hour()*60 + now.Minute()
	dow := int(now.Weekday())
	if dow == 0 {
		dow = 7
	}
	prevDow := dow - 1
	if prevDow == 0 {
		prevDow = 7
	}
	for _, w := range cfg.Windows {
		sh, sm, ok1 := parseHM(w.Start)
		eh, em, ok2 := parseHM(w.End)
		if !ok1 || !ok2 {
			continue
		}
		s, e := sh*60+sm, eh*60+em
		has := func(d int) bool {
			if len(w.Days) == 0 {
				return true
			}
			for _, x := range w.Days {
				if x == d {
					return true
				}
			}
			return false
		}
		if s == e {
			if has(dow) {
				return true
			}
			continue
		}
		if s < e {
			if has(dow) && cur >= s && cur < e {
				return true
			}
		} else {
			if has(dow) && cur >= s {
				return true
			}
			if has(prevDow) && cur < e {
				return true
			}
		}
	}
	return false
}

func windowsText(cfg *lotteryConfig) string {
	if cfg.WindowsEnabled != 1 || len(cfg.Windows) == 0 {
		return ""
	}
	names := map[int]string{1: "周一", 2: "周二", 3: "周三", 4: "周四", 5: "周五", 6: "周六", 7: "周日"}
	out := []string{}
	for _, w := range cfg.Windows {
		ds := []string{}
		for _, d := range w.Days {
			if n, ok := names[d]; ok {
				ds = append(ds, n)
			}
		}
		prefix := "每天"
		if len(ds) > 0 {
			prefix = strings.Join(ds, "、")
		}
		out = append(out, prefix+" "+w.Start+"-"+w.End)
	}
	return strings.Join(out, "; ")
}

func nextOpenSeconds(cfg *lotteryConfig, now time.Time) int {
	if cfg.WindowsEnabled != 1 || len(cfg.Windows) == 0 {
		return 0
	}
	if windowTSOpen(cfg, now) {
		return 0
	}
	base := now.Truncate(time.Minute)
	for k := 1; k <= 11520; k++ {
		t := base.Add(time.Duration(k) * time.Minute)
		if windowTSOpen(cfg, t) {
			return int(t.Sub(now) / time.Second)
		}
	}
	return -1
}

type lotteryWindowState struct {
	Open           bool   `json:"open"`
	Reason         string `json:"reason"`
	ReasonText     string `json:"reason_text"`
	Text           string `json:"text"`
	NextOpenAt     string `json:"next_open_at"`
	NextCloseAt    string `json:"next_close_at"`
	SecondsToOpen  int    `json:"seconds_to_open"`
	SecondsToClose int    `json:"seconds_to_close"`
	ServerTime     string `json:"server_time"`
	MyAllowed      bool   `json:"my_allowed"`
}

func windowState(cfg *lotteryConfig, now time.Time) lotteryWindowState {
	res := lotteryWindowState{
		Reason: "open", ServerTime: tsString(now), MyAllowed: true,
	}
	if cfg.Enabled != 1 {
		res.Reason, res.ReasonText, res.MyAllowed = "disabled", "抽奖活动已关闭", false
		return res
	}
	switch dateRangeState(cfg, now) {
	case 1:
		res.Reason, res.ReasonText, res.MyAllowed = "before_start", "抽奖活动还没开始", false
		return res
	case 2:
		res.Reason, res.ReasonText, res.MyAllowed = "after_end", "抽奖活动已经结束", false
		return res
	}
	if cfg.WindowsEnabled != 1 || len(cfg.Windows) == 0 {
		res.Open = true
		return res
	}
	res.Text = windowsText(cfg)
	if !windowTSOpen(cfg, now) {
		if left := nextOpenSeconds(cfg, now); left > 0 {
			res.SecondsToOpen = left
			res.NextOpenAt = tsString(now.Add(time.Duration(left) * time.Second))
		}
		res.Reason, res.ReasonText, res.MyAllowed = "outside_window", "现在不在抽奖时间内", false
		return res
	}
	res.Open = true
	k := 1
	for k <= 11520 && windowTSOpen(cfg, now.Add(time.Duration(k)*time.Minute)) {
		k++
	}
	if k <= 11520 {
		res.SecondsToClose = k*60 - int(now.Unix()%60)
		res.NextCloseAt = tsString(now.Add(time.Duration(res.SecondsToClose) * time.Second))
	}
	return res
}

func cooldownLeft(cfg *lotteryConfig, last string, found bool, now time.Time) int {
	if cfg.CooldownSeconds <= 0 || !found {
		return 0
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", last, time.Local)
	if err != nil {
		return 0
	}
	left := int(t.Unix()) + cfg.CooldownSeconds - int(now.Unix())
	if left > 0 {
		return left
	}
	return 0
}

func dailyTotalLeft(cfg *lotteryConfig, count int) int {
	if cfg.DailyTotalLimit <= 0 {
		return -1
	}
	left := cfg.DailyTotalLimit - count
	if left < 0 {
		return 0
	}
	return left
}

func dailyLeft(cfg *lotteryConfig, today int) int {
	if cfg.DailyLimit <= 0 {
		return -1
	}
	left := cfg.DailyLimit - today
	if left < 0 {
		return 0
	}
	return left
}

func weeklyLeft(cfg *lotteryConfig, week int) int {
	if cfg.WeekLimit <= 0 {
		return -1
	}
	left := cfg.WeekLimit - week
	if left < 0 {
		return 0
	}
	return left
}

func totalLeft(cfg *lotteryConfig, u *store.LotteryUser, total, today, week int) int {
	quota := u.Quota
	if quota < 0 {
		quota = cfg.PerUserLimit
	}
	left := quota - total
	if left < 0 {
		left = 0
	}
	if d := dailyLeft(cfg, today); d >= 0 && d < left {
		left = d
	}
	if w := weeklyLeft(cfg, week); w >= 0 && w < left {
		left = w
	}
	return left
}
