package store

import (
	"context"
	"time"
)

// Content domain types. They mirror the PHP API's read shapes; content handlers
// decide which fields a caller may see (e.g. contributor_qq is admin-only).

type Category struct {
	ID        int64
	ParentID  int64
	Name      string
	Color     string
	Icon      string
	SortOrder int64
	CreatedAt string
}

type App struct {
	ID            int64
	CategoryID    *int64
	Name          string
	Icon          string
	Version       string
	Description   *string
	Screenshots   []string
	ContributorQQ string
	PackageName   string
	DownloadCount int64
	Rating        float64
	SortOrder     int64
	IsActive      int64
	CreatedAt     string
	UpdatedAt     string
	PackID        *int64
	IsTop         int64
	IsFeatured    int64
	ReleaseDate   string
	NewUntil      *string
	IsNew         int64
	CategoryName  *string
	CategoryColor *string
}

type PanLink struct {
	ID        int64
	AppID     int64
	PanType   string
	Label     string
	URL       string
	Password  string
	SortOrder int64
	IsActive  int64
}

type PackItem struct {
	ID            int64
	Name          string
	Icon          string
	Version       string
	DownloadCount int64
	SortOrder     int64
}

type ParentPack struct {
	ID   int64
	Name string
	Icon string
}

type AppDetail struct {
	App
	PanLinks   []PanLink
	PackItems  []PackItem
	ParentPack *ParentPack
}

type Banner struct {
	ID        int64
	Image     string
	Title     string
	AppID     *int64
	URL       string
	SortOrder int64
	IsActive  int64
	CreatedAt string
	AppName   *string
}

// Contributor is the row shape both contributors (public) and
// contributor_apps (admin) aggregate into: one entry per QQ with app names.
type Contributor struct {
	ID        int64
	QQ        string
	Name      string
	Bio       string
	SortOrder int64
	AppNames  []string
}

type StatsTopLink struct {
	ID    int64
	Label string
	Cnt   int64
}

type StatsTopApp struct {
	ID   int64
	Name string
	Icon string
	Cnt  int64
}

type Stats struct {
	TotalApps      int64
	TotalDownloads int64
	TotalClicks    int64
	TodayClicks    int64
	TopLinks       []StatsTopLink
	TopApps        []StatsTopApp
	TopAppsToday   []StatsTopApp
}

// AppFilter is the apps list query. PackID is nil when the client did not send
// pack_id (which is different from pack_id=0, see CONTRACT-NOTES §6.28).
type AppFilter struct {
	CategoryID      int64
	Keyword         string
	PackID          *int64
	IncludeInactive bool
}

type CrashReport struct {
	ID             int64  `json:"id"`
	Device         string `json:"device"`
	AndroidVersion string `json:"android_version"`
	AppVersion     string `json:"app_version"`
	Stack          string `json:"stack"`
	IP             string `json:"ip"`
	CreatedAt      string `json:"created_at"`
}

type HarmReport struct {
	ID        int64  `json:"id"`
	AppID     int64  `json:"app_id"`
	AppName   string `json:"app_name"`
	Content   string `json:"content"`
	Contact   string `json:"contact"`
	Status    int64  `json:"status"`
	IP        string `json:"ip"`
	CreatedAt string `json:"created_at"`
}

// VideoRow is one message row that still carries a video object.
type VideoRow struct {
	Table     string
	ID        int64
	Video     string
	Size      int64
	CreatedAt string
}

// AdminContentStore is the moderation/storage surface: crash and harm report
// lists plus video usage and cleanup.
type AdminContentStore interface {
	ListCrashReports(ctx context.Context, limit int) ([]CrashReport, error)
	ListHarmReports(ctx context.Context, limit int) ([]HarmReport, error)
	DeleteHarmReport(ctx context.Context, id int64) error
	SetHarmReportStatus(ctx context.Context, id int64, status int64) error

	ListVideoRows(ctx context.Context) ([]VideoRow, error)
	ClearVideo(ctx context.Context, table string, id int64) error
	CountCleanedVideos(ctx context.Context) (int, error)
}

// ContentStore is the read/write surface of the public content domain. It is
// kept apart from Store so neither has to carry the other's methods.
type ContentStore interface {
	ListCategories(ctx context.Context) ([]Category, error)
	ListApps(ctx context.Context, f AppFilter) ([]App, error)
	GetAppDetail(ctx context.Context, id int64, includeInactive bool) (*AppDetail, error)
	ListBanners(ctx context.Context) ([]Banner, error)
	// ClickLink records a click and bumps the app's download_count. It returns
	// ErrNotFound when the link does not exist or is inactive.
	ClickLink(ctx context.Context, linkID int64, ip, userAgent, referer string) (*PanLink, error)

	GetSetting(ctx context.Context, key string) (string, bool, error)
	ListContributors(ctx context.Context) ([]Contributor, error)

	InsertCrashReport(ctx context.Context, r CrashReport) error
	InsertHarmReport(ctx context.Context, r HarmReport) error
	CountHarmReports(ctx context.Context, ip string, appID *int64, since time.Time) (int, error)

	Stats(ctx context.Context) (*Stats, error)
}
