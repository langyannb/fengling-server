package store

import (
	"context"
	"errors"
	"fmt"
)

type LotteryUser struct {
	ID         int64
	Quota      int // -1 = follow per_user_limit
	ResetAt    *string
	DayResetAt *string
}

type LotteryPrize struct {
	ID          int64
	Name        string
	CardType    string
	Description string
	SortOrder   int64
	Weight      int
	Left        int
	IsActive    int
	CreatedAt   string
}

type LotteryCode struct {
	ID        int64
	PrizeID   int64
	Code      string
	UserID    int64
	UsedAt    *string
	CreatedAt string
}

type LotteryDraw struct {
	ID        int64
	UserID    int64
	PrizeID   int64
	CodeID    int64
	Code      string
	CreatedAt string
}

type LotteryRecord struct {
	ID        int64
	PrizeID   int64
	PrizeName string
	CardType  string
	Code      string
	CreatedAt string
}

type LotteryDrawRequest struct {
	UserID          int64
	DefaultPerUser  int
	DailyLimit      int
	WeekLimit       int
	DailyTotalLimit int
	DayStart        string
	DayEnd          string
	WeekStart       string
	WeekEnd         string
}

type LotteryDrawResult struct {
	ID        int64
	PrizeID   int64
	PrizeName string
	CardType  string
	Code      string
}

// ErrLotteryNoStock means every active prize is out of codes.
var ErrLotteryNoStock = errors.New("lottery: no stock")

// LotteryLimitError reports which limit rejected a draw.
type LotteryLimitError struct {
	Kind string // total | daily | week | quota
}

func (e *LotteryLimitError) Error() string { return "lottery limit: " + e.Kind }

type LotteryStore interface {
	GetLotteryUser(ctx context.Context, userID int64) (*LotteryUser, error)
	ListLotteryPrizes(ctx context.Context) ([]LotteryPrize, error)
	ListLotteryRecords(ctx context.Context, userID int64, offset, limit int) ([]LotteryRecord, int, error)
	LotteryCounts(ctx context.Context, userID int64, dayStart, dayEnd, weekStart, weekEnd string) (total, today, week int, err error)
	LotteryGlobalCount(ctx context.Context, start, end string) (int, error)
	LastLotteryDrawAt(ctx context.Context, userID int64) (string, bool, error)
	DrawLottery(ctx context.Context, req LotteryDrawRequest) (*LotteryDrawResult, error)
	GetSetting(ctx context.Context, key string) (string, bool, error)
}

var _ = fmt.Sprintf
