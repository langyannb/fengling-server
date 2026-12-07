// Package contenthandler implements the public content domain actions:
// categories/apps/banners/link_click/version/about/notice/contributors/
// crash_report/harm_report/video_config/stats.
package contenthandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store   store.ContentStore
	admin   store.AdminContentStore
	comment store.CommentStore
}

// Register attaches this batch's handlers. The store passed by main always
// implements ContentStore; panic at startup if a future store does not.
func Register(r *httpapi.Registry, st store.Store) {
	cs, ok := st.(store.ContentStore)
	if !ok {
		panic("store does not implement store.ContentStore")
	}
	as, ok := st.(store.AdminContentStore)
	if !ok {
		panic("store does not implement store.AdminContentStore")
	}
	cms, ok := st.(store.CommentStore)
	if !ok {
		panic("store does not implement store.CommentStore")
	}
	a := &api{store: cs, admin: as, comment: cms}
	r.Register("categories", a.categories)
	r.Register("apps", a.apps)
	r.Register("app_detail", a.appDetail)
	r.Register("banners", a.banners)
	r.Register("link_click", a.linkClick)
	r.Register("version", a.version)
	r.Register("about_config_get", a.aboutConfigGet)
	r.Register("notice_get", a.noticeGet)
	r.Register("contributors", a.contributors)
	r.Register("contributor_apps", a.contributorApps)
	r.Register("crash_report", a.crashReport)
	r.Register("harm_report", a.harmReport)
	r.Register("video_config", a.videoConfig)
	r.Register("stats", a.stats)
	r.Register("crash_reports", a.crashReports)
	r.Register("harm_reports", a.harmReports)
	r.Register("harm_report_delete", a.harmReportDelete)
	r.Register("harm_report_status", a.harmReportStatus)
	r.Register("comments", a.comments)
	r.Register("comment_admin_list", a.commentAdminList)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func isAdmin(c *httpapi.Ctx) bool { return c.User != nil && c.User.IsAdmin() }

// truncateRunes matches mb_substr($s, 0, $max): it counts code points, not bytes.
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
