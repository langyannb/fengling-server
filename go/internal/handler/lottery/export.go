package lotteryhandler

import (
	"context"
	"time"

	"github.com/fengling/share-server/internal/store"
)

// Exported aliases/functions for the admin lottery handlers.
type Config = lotteryConfig
type Window = lotteryWindow
type WindowState = lotteryWindowState

func LoadConfig(ctx context.Context, l store.LotteryStore) (*Config, error) {
	return loadConfig(ctx, l)
}

func WindowStateOf(cfg *Config, now time.Time) WindowState { return windowState(cfg, now) }
func DailyTotalLeftOf(cfg *Config, count int) int          { return dailyTotalLeft(cfg, count) }
func DailyLeftOf(cfg *Config, today int) int               { return dailyLeft(cfg, today) }
func WeeklyLeftOf(cfg *Config, week int) int               { return weeklyLeft(cfg, week) }

func LeftFor(cfg *Config, u *store.LotteryUser, total, today, week int) int {
	return totalLeft(cfg, u, total, today, week)
}

func DayWindowOf(cfg *Config, now time.Time) (time.Time, time.Time)  { return dayWindow(cfg, now) }
func WeekWindowOf(cfg *Config, now time.Time) (time.Time, time.Time) { return weekWindow(cfg, now) }
func TS(t time.Time) string                                          { return tsString(t) }
func ParseHMValue(v string) (int, int, bool)                         { return parseHM(v) }
func NormalizeHMValue(v string) string                               { return normalizeHM(v) }
func WindowTSOpen(cfg *Config, now time.Time) bool                   { return windowTSOpen(cfg, now) }
func WindowsTextOf(cfg *Config) string                               { return windowsText(cfg) }
func FlagValue(v any) int                                            { return flag(v) }
