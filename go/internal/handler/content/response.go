package contenthandler

import (
	"github.com/fengling/share-server/internal/store"
)

type categoryResp struct {
	ID        int64  `json:"id"`
	ParentID  int64  `json:"parent_id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	Icon      string `json:"icon"`
	SortOrder int64  `json:"sort_order"`
	CreatedAt string `json:"created_at"`
}

type appBaseResp struct {
	ID            int64    `json:"id"`
	CategoryID    *int64   `json:"category_id"`
	Name          string   `json:"name"`
	Icon          string   `json:"icon"`
	Version       string   `json:"version"`
	Description   *string  `json:"description"`
	Screenshots   []string `json:"screenshots"`
	ContributorQQ *string  `json:"contributor_qq,omitempty"`
	PackageName   string   `json:"package_name"`
	DownloadCount int64    `json:"download_count"`
	Rating        float64  `json:"rating"`
	SortOrder     int64    `json:"sort_order"`
	IsActive      int64    `json:"is_active"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	PackID        *int64   `json:"pack_id"`
	IsTop         int64    `json:"is_top"`
	IsFeatured    int64    `json:"is_featured"`
	ReleaseDate   string   `json:"release_date"`
	IsNew         int64    `json:"is_new"`
	NewUntil      *string  `json:"new_until"`
	CategoryName  *string  `json:"category_name"`
}

type appResp struct {
	appBaseResp
	CategoryColor *string `json:"category_color"`
}

type panLinkResp struct {
	ID       int64  `json:"id"`
	PanType  string `json:"pan_type"`
	Label    string `json:"label"`
	URL      string `json:"url"`
	Password string `json:"password"`
}

type packItemResp struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Icon          string `json:"icon"`
	Version       string `json:"version"`
	DownloadCount int64  `json:"download_count"`
}

type parentPackResp struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type appDetailResp struct {
	appBaseResp
	PanLinks   []panLinkResp   `json:"pan_links"`
	PackItems  []packItemResp  `json:"pack_items"`
	ParentPack *parentPackResp `json:"parent_pack"`
}

type bannerResp struct {
	ID        int64   `json:"id"`
	Image     string  `json:"image"`
	Title     string  `json:"title"`
	AppID     *int64  `json:"app_id"`
	URL       string  `json:"url"`
	SortOrder int64   `json:"sort_order"`
	IsActive  int64   `json:"is_active"`
	CreatedAt string  `json:"created_at"`
	AppName   *string `json:"app_name"`
}

type publicContributorResp struct {
	ID       int64    `json:"id"`
	Avatar   string   `json:"avatar"`
	Name     string   `json:"name"`
	Bio      string   `json:"bio"`
	AppNames []string `json:"app_names"`
}

type adminContributorResp struct {
	ID       int64    `json:"id"`
	QQ       string   `json:"qq"`
	Name     string   `json:"name"`
	Bio      string   `json:"bio"`
	AppNames []string `json:"app_names"`
}

func toAppBase(a store.App, admin bool) appBaseResp {
	r := appBaseResp{
		ID:            a.ID,
		CategoryID:    a.CategoryID,
		Name:          a.Name,
		Icon:          a.Icon,
		Version:       a.Version,
		Description:   a.Description,
		Screenshots:   a.Screenshots,
		PackageName:   a.PackageName,
		DownloadCount: a.DownloadCount,
		Rating:        a.Rating,
		SortOrder:     a.SortOrder,
		IsActive:      a.IsActive,
		CreatedAt:     a.CreatedAt,
		UpdatedAt:     a.UpdatedAt,
		PackID:        a.PackID,
		IsTop:         a.IsTop,
		IsFeatured:    a.IsFeatured,
		ReleaseDate:   a.ReleaseDate,
		IsNew:         a.IsNew,
		NewUntil:      a.NewUntil,
		CategoryName:  a.CategoryName,
	}
	if r.Screenshots == nil {
		r.Screenshots = []string{}
	}
	if admin {
		qq := a.ContributorQQ
		r.ContributorQQ = &qq
	}
	return r
}
