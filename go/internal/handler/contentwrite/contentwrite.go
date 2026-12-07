// Package contentwritehandler implements the basic content write actions:
// categories, apps, pan links, banners, settings rows and contributors.
package contentwritehandler

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store   store.ContentAdminStore
	comment store.CommentStore
}

func adminOnly(h httpapi.HandlerFunc) httpapi.HandlerFunc {
	return func(c *httpapi.Ctx) error {
		if !c.User.IsAdmin() {
			return httpapi.NewError(403, "没有权限, 仅管理员可操作")
		}
		return h(c)
	}
}

func Register(r *httpapi.Registry, st store.Store) {
	cs, ok := st.(store.ContentAdminStore)
	if !ok {
		panic("store does not implement store.ContentAdminStore")
	}
	cms, ok := st.(store.CommentStore)
	if !ok {
		panic("store does not implement store.CommentStore")
	}
	a := &api{store: cs, comment: cms}
	r.Register("category_create", adminOnly(a.categoryCreate))
	r.Register("category_update", adminOnly(a.categoryUpdate))
	r.Register("category_delete", adminOnly(a.categoryDelete))
	r.Register("app_create", adminOnly(a.appCreate))
	r.Register("app_update", adminOnly(a.appUpdate))
	r.Register("app_delete", adminOnly(a.appDelete))
	r.Register("link_create", adminOnly(a.linkCreate))
	r.Register("link_update", adminOnly(a.linkUpdate))
	r.Register("link_delete", adminOnly(a.linkDelete))
	r.Register("banner_create", adminOnly(a.bannerCreate))
	r.Register("banner_update", adminOnly(a.bannerUpdate))
	r.Register("banner_delete", adminOnly(a.bannerDelete))
	r.Register("version_update", adminOnly(a.versionUpdate))
	r.Register("about_config_set", adminOnly(a.aboutConfigSet))
	r.Register("notice_set", adminOnly(a.noticeSet))
	r.Register("contributor_create", adminOnly(a.contributorCreate))
	r.Register("contributor_update", adminOnly(a.contributorUpdate))
	r.Register("contributor_delete", adminOnly(a.contributorDelete))
	r.Register("comment_add", a.commentAdd)
	r.Register("comment_delete", a.commentDelete)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("content write error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func isHTTPURL(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func validDate(v string) bool {
	if v == "" || !dateRe.MatchString(v) {
		return false
	}
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func flag01(c *httpapi.Ctx, key string, def int64) int64 {
	v := int64(c.Int(key, int(def)))
	if v == 1 {
		return 1
	}
	return 0
}

func floatParam(c *httpapi.Ctx, key string, def float64) float64 {
	v, ok := c.Params.Get(key)
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return t
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f
		}
	}
	return 0
}

// normalizeScreenshots validates the JSON array string and returns canonical JSON.
func normalizeScreenshots(raw string) (string, string) {
	if strings.TrimSpace(raw) == "" {
		return "", ""
	}
	var list []string
	if json.Unmarshal([]byte(raw), &list) != nil {
		return "", "介绍图片格式不正确"
	}
	if len(list) > 20 {
		return "", "介绍图片最多 20 张"
	}
	for _, s := range list {
		if utf8.RuneCountInString(s) > 500 {
			return "", "介绍图片地址过长"
		}
	}
	out, _ := json.Marshal(list)
	return string(out), ""
}

func settingsJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
