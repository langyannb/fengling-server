package store

import "context"

type NewCategory struct {
	Name      string
	Color     string
	Icon      string
	ParentID  int64
	SortOrder int64
}

type CategoryUpdate struct {
	Name      *string
	Color     *string
	Icon      *string
	ParentID  *int64
	SortOrder *int64
}

type NewApp struct {
	CategoryID    *int64
	Name          string
	Icon          string
	Version       string
	Description   string
	Screenshots   string
	ContributorQQ string
	PackageName   string
	Rating        float64
	SortOrder     int64
	PackID        *int64
	IsTop         int64
	IsFeatured    int64
	IsActive      int64
	ReleaseDate   *string
	NewUntil      *string
}

type AppUpdate struct {
	Name          *string
	CategoryID    *int64
	SetCategory   bool
	Icon          *string
	Version       *string
	Description   *string
	Screenshots   *string
	PackageName   *string
	Rating        *float64
	SortOrder     *int64
	IsActive      *int64
	PackID        *int64
	SetPack       bool
	IsTop         *int64
	IsFeatured    *int64
	ContributorQQ *string
	ReleaseDate   *string
	SetRelease    bool
	SetNewUntil   bool
	NewUntil      *string
}

type NewLink struct {
	AppID    int64
	PanType  string
	Label    string
	URL      string
	Password string
}

type LinkUpdate struct {
	PanType   *string
	Label     *string
	URL       *string
	Password  *string
	SortOrder *int64
}

type NewBanner struct {
	Image     string
	Title     string
	AppID     *int64
	URL       string
	SortOrder int64
	IsActive  int64
}

type BannerUpdate struct {
	Image     *string
	Title     *string
	AppID     *int64
	SetApp    bool
	URL       *string
	SortOrder *int64
	IsActive  *int64
}

type NewContributor struct {
	QQ        string
	Name      string
	Bio       string
	SortOrder int64
}

type ContributorUpdate struct {
	Name      *string
	Bio       *string
	SortOrder *int64
}

// ContentAdminStore is the write surface for categories/apps/links/banners/
// contributors and the settings rows these actions write.
type ContentAdminStore interface {
	CategoryExists(ctx context.Context, id int64) (bool, error)
	CategoryNameExists(ctx context.Context, name string, excludeID int64) (bool, error)
	CreateCategory(ctx context.Context, c NewCategory) (int64, error)
	UpdateCategory(ctx context.Context, id int64, u CategoryUpdate) error
	DeleteCategory(ctx context.Context, id int64) error

	AppExists(ctx context.Context, id int64) (bool, error)
	CreateApp(ctx context.Context, a NewApp) (int64, error)
	UpdateApp(ctx context.Context, id int64, u AppUpdate) error
	DeleteApp(ctx context.Context, id int64) error

	CreateLink(ctx context.Context, l NewLink) (int64, error)
	UpdateLink(ctx context.Context, id int64, u LinkUpdate) error
	DeleteLink(ctx context.Context, id int64) error

	CreateBanner(ctx context.Context, b NewBanner) (int64, error)
	UpdateBanner(ctx context.Context, id int64, u BannerUpdate) error
	DeleteBanner(ctx context.Context, id int64) error

	ContributorQQExists(ctx context.Context, qq string, excludeID int64) (bool, error)
	CreateContributor(ctx context.Context, c NewContributor) (int64, error)
	UpdateContributor(ctx context.Context, id int64, u ContributorUpdate) error
	DeleteContributor(ctx context.Context, id int64) error

	GetSetting(ctx context.Context, key string) (string, bool, error)
	SetSettingValue(ctx context.Context, key, value string) error
}
