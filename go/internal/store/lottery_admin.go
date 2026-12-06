package store

import (
	"context"
	"errors"
)

// ErrPrizeHasDraws blocks deleting a prize that users have already won.
var ErrPrizeHasDraws = errors.New("lottery: prize has draws")

type AdminLotteryPrize struct {
	ID          int64
	Name        string
	CardType    string
	Description string
	SortOrder   int64
	Weight      int64
	IsActive    int64
	Total       int64
	Used        int64
	Left        int64
	CreatedAt   string
}

type AdminLotteryCode struct {
	ID           int64
	PrizeID      int64
	PrizeName    string
	CardType     string
	Code         string
	Status       string
	UserID       int64
	UserNickname string
	UsedAt       string
	CreatedAt    string
}

type AdminLotteryDraw struct {
	ID        int64
	UserID    int64
	Nickname  string
	Username  string
	PrizeName string
	CardType  string
	Code      string
	CreatedAt string
}

type LotteryPrizeInput struct {
	ID          int64
	Name        string
	CardType    string
	Description string
	SortOrder   int64
	IsActive    int64
	Weight      int64
}

type AdminCodeFilter struct {
	PrizeID int64
	Status  string // all | unused | used
	Keyword string
	Offset  int
	Limit   int
}

type ActivityResetResult struct {
	Mode           string
	Users          int
	DrawsDeleted   int
	CodesReleased  int
	NoticesDeleted int
}

type LotteryAdminStore interface {
	ListAdminPrizes(ctx context.Context) ([]AdminLotteryPrize, error)
	GetPrizeExists(ctx context.Context, id int64) (bool, error)
	PrizeNameExists(ctx context.Context, name string, excludeID int64) (bool, error)
	CreatePrize(ctx context.Context, p LotteryPrizeInput) (int64, error)
	UpdatePrize(ctx context.Context, p LotteryPrizeInput) error
	PrizeDrawCount(ctx context.Context, prizeID int64) (int, error)
	DeletePrize(ctx context.Context, prizeID int64) (deletedCodes int, err error)
	CountPrizeUnused(ctx context.Context, prizeID int64) (int, error)

	ListAdminCodes(ctx context.Context, f AdminCodeFilter) (
		rows []AdminLotteryCode, total, unused, used int, err error)
	ImportCodes(ctx context.Context, prizeID int64, codes []string) (added int, err error)
	// DeleteCodes deletes by status: all (also draws, requires prizeID),
	// used (user_id>0) or unused (user_id=0).
	DeleteCodes(ctx context.Context, prizeID int64, status string) (deleted int, err error)

	ListAdminDraws(ctx context.Context, prizeID int64, keyword string, offset, limit int) ([]AdminLotteryDraw, int, error)

	SetUserQuota(ctx context.Context, userID, quota int64) error
	SetAllQuota(ctx context.Context, quota int64) (int, error)
	ResetUserQuota(ctx context.Context, userID int64, daily bool) error
	ResetAllQuotas(ctx context.Context, daily bool) (int, error)
	ActivityReset(ctx context.Context, mode string, releaseCodes, clearNotices bool) (*ActivityResetResult, error)

	GetSetting(ctx context.Context, key string) (string, bool, error)
	SetSettingValue(ctx context.Context, key, value string) error
}
