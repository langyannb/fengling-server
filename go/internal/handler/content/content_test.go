package contenthandler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fengling/share-server/internal/config"
	contenthandler "github.com/fengling/share-server/internal/handler/content"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setup(t *testing.T) (*httpapi.Server, *store.Memory, *httpapi.Registry) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	contenthandler.Register(reg, st)
	return httpapi.New(cfg, st, reg, nil), st, reg
}

func seedUser(t *testing.T, st *store.Memory, username, role string) string {
	t.Helper()
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: "x", Nickname: username,
		Email: username + "@example.com", EmailVerified: 1, Role: role, IsActive: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	token := "tok-" + username
	if err := st.UpdateUserToken(t.Context(), id, token); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(t.Context(), id, token); err != nil {
		t.Fatal(err)
	}
	return token
}

func do(srv http.Handler, method, action, query, body string, headers map[string]string) *httptest.ResponseRecorder {
	url := "/api.php?action=" + action
	if query != "" {
		url += "&" + query
	}
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func get(srv http.Handler, action, query string, headers map[string]string) *httptest.ResponseRecorder {
	return do(srv, http.MethodGet, action, query, "", headers)
}

func post(srv http.Handler, action, body string, headers map[string]string) *httptest.ResponseRecorder {
	return do(srv, http.MethodPost, action, "", body, headers)
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("not JSON: %v body=%s", err, rec.Body.String())
	}
	return e
}

func expectOK(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 0 || e.Msg != "" {
		t.Fatalf("envelope code %d msg %q", e.Code, e.Msg)
	}
	return e
}

func expectErr(t *testing.T, rec *httptest.ResponseRecorder, status, code int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d, body %s", rec.Code, status, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != code || e.Msg != msg {
		t.Fatalf("got code %d msg %q, want %d %q", e.Code, e.Msg, code, msg)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"data"`)) {
		t.Fatal("error response must not include data")
	}
}

func ptrInt(v int64) *int64   { return &v }
func ptrStr(v string) *string { return &v }

func TestContentRegistry(t *testing.T) {
	_, _, reg := setup(t)
	impl, total := reg.Stats()
	if total != 140 {
		t.Fatalf("total %d", total)
	}
	if impl != 20 {
		t.Fatalf("implemented %d, want 20", impl)
	}
	for _, name := range []string{
		"banners", "categories", "apps", "app_detail", "link_click", "version",
		"about_config_get", "notice_get", "contributors", "contributor_apps",
		"crash_report", "harm_report", "video_config", "stats",
		"crash_reports", "harm_reports", "harm_report_delete", "harm_report_status",
		"comments", "comment_admin_list",
	} {
		if a := reg.Get(name); a == nil || !a.Implemented {
			t.Fatalf("%s not implemented", name)
		}
	}
}

func TestCategoriesTopLevelArray(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddCategory(store.Category{ID: 2, ParentID: 1, Name: "child", Color: "#fff", Icon: "i"})
	st.AddCategory(store.Category{ID: 1, ParentID: 0, Name: "root", Color: "#000"})

	e := expectOK(t, get(srv, "categories", "", nil))
	var rows []map[string]any
	if err := json.Unmarshal(e.Data, &rows); err != nil {
		t.Fatalf("data is not an array: %s", e.Data)
	}
	if len(rows) != 2 || rows[0]["name"] != "root" || rows[1]["parent_id"].(float64) != 1 {
		t.Fatalf("unexpected rows: %s", e.Data)
	}
	if rows[0]["sort_order"].(float64) != 0 {
		t.Fatalf("sort_order type/shape: %s", e.Data)
	}
}

func TestAppsVisibilityAndContributorQQ(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddCategory(store.Category{ID: 7, Name: "工具", Color: "#4C6FFF"})
	st.AddApp(store.App{
		ID: 1, CategoryID: ptrInt(7), Name: "Active", IsActive: 1, ContributorQQ: "123456",
		Screenshots: []string{"a.png"}, Rating: 4.5, DownloadCount: 3, IsTop: 1,
	})
	st.AddApp(store.App{ID: 2, Name: "Hidden", IsActive: 0})
	st.AddApp(store.App{
		ID: 3, Name: "Fresh", IsActive: 1, NewUntil: ptrStr(time.Now().Add(48 * time.Hour).Format("2006-01-02 15:04:05")),
	})
	admin := seedUser(t, st, "admin", "admin")

	e := expectOK(t, get(srv, "apps", "", nil))
	if bytes.Contains(e.Data, []byte("contributor_qq")) {
		t.Fatalf("public apps leaked contributor_qq: %s", e.Data)
	}
	var public []struct {
		ID            int64   `json:"id"`
		CategoryName  *string `json:"category_name"`
		CategoryColor *string `json:"category_color"`
		IsNew         int     `json:"is_new"`
		IsActive      int     `json:"is_active"`
	}
	if err := json.Unmarshal(e.Data, &public); err != nil {
		t.Fatal(err)
	}
	if len(public) != 2 {
		t.Fatalf("public sees %d apps, want 2 (inactive hidden)", len(public))
	}
	for _, a := range public {
		if a.ID == 2 {
			t.Fatal("inactive app leaked to public")
		}
	}
	if public[0].CategoryColor == nil || *public[0].CategoryColor != "#4C6FFF" {
		t.Fatalf("category join missing: %s", e.Data)
	}
	if public[1].IsNew != 1 {
		t.Fatalf("is_new should be 1 for fresh app: %s", e.Data)
	}

	h := map[string]string{"Authorization": "Bearer " + admin}
	e = expectOK(t, get(srv, "apps", "include_inactive=1", h))
	if !bytes.Contains(e.Data, []byte(`"contributor_qq":"123456"`)) {
		t.Fatalf("admin should see contributor_qq: %s", e.Data)
	}
	var adminRows []map[string]any
	if err := json.Unmarshal(e.Data, &adminRows); err != nil {
		t.Fatal(err)
	}
	if len(adminRows) != 3 {
		t.Fatalf("admin sees %d apps, want 3", len(adminRows))
	}

	// Non-admin include_inactive is ignored.
	user := seedUser(t, st, "user", "user")
	e = expectOK(t, get(srv, "apps", "include_inactive=1", map[string]string{"Authorization": "Bearer " + user}))
	var userRows []map[string]any
	_ = json.Unmarshal(e.Data, &userRows)
	if len(userRows) != 2 {
		t.Fatalf("non-admin saw %d apps, want 2", len(userRows))
	}
}

func TestAppsFilters(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddCategory(store.Category{ID: 10, Name: "parent"})
	st.AddCategory(store.Category{ID: 11, ParentID: 10, Name: "child"})
	st.AddApp(store.App{ID: 1, CategoryID: ptrInt(10), Name: "Alpha", IsActive: 1})
	st.AddApp(store.App{ID: 2, CategoryID: ptrInt(11), Name: "Beta", IsActive: 1})
	st.AddApp(store.App{ID: 3, CategoryID: ptrInt(11), Name: "Gamma", IsActive: 1})

	e := expectOK(t, get(srv, "apps", "category_id=10", nil))
	var rows []map[string]any
	_ = json.Unmarshal(e.Data, &rows)
	if len(rows) != 3 {
		t.Fatalf("parent category should include children, got %d", len(rows))
	}

	e = expectOK(t, get(srv, "apps", "keyword=be", nil))
	_ = json.Unmarshal(e.Data, &rows)
	if len(rows) != 1 || rows[0]["name"] != "Beta" {
		t.Fatalf("keyword filter: %s", e.Data)
	}

	e = expectOK(t, get(srv, "apps", "pack_id=0", nil))
	_ = json.Unmarshal(e.Data, &rows)
	if len(rows) != 0 {
		t.Fatalf("pack_id=0 must filter on pack_id 0, got %d", len(rows))
	}
}

func TestAppDetail(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddCategory(store.Category{ID: 4, Name: "工具"})
	st.AddApp(store.App{ID: 1, CategoryID: ptrInt(4), Name: "App", IsActive: 1, ContributorQQ: "999"})
	st.AddApp(store.App{ID: 2, Name: "Off", IsActive: 0})
	link := st.AddPanLink(store.PanLink{
		AppID: 1, PanType: "uc", Label: "UC", URL: "https://example.com", Password: "abcd", IsActive: 1,
	})
	_ = link
	admin := seedUser(t, st, "admin", "admin")

	e := expectOK(t, get(srv, "app_detail", "id=1", nil))
	if bytes.Contains(e.Data, []byte("contributor_qq")) {
		t.Fatalf("public detail leaked contributor_qq: %s", e.Data)
	}
	var d struct {
		ID       int64 `json:"id"`
		PanLinks []struct {
			URL string `json:"url"`
		} `json:"pan_links"`
		PackItems  []any `json:"pack_items"`
		ParentPack any   `json:"parent_pack"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.ID != 1 || len(d.PanLinks) != 1 || d.PanLinks[0].URL != "https://example.com" {
		t.Fatalf("detail shape: %s", e.Data)
	}
	if d.PackItems == nil || d.ParentPack != nil {
		t.Fatalf("empty arrays/null expected: %s", e.Data)
	}

	expectErr(t, get(srv, "app_detail", "", nil), http.StatusBadRequest, 1, "软件不存在")
	expectErr(t, get(srv, "app_detail", "id=2", nil), http.StatusBadRequest, 1, "软件不存在")

	e = expectOK(t, get(srv, "app_detail", "id=1", map[string]string{"Authorization": "Bearer " + admin}))
	if !bytes.Contains(e.Data, []byte(`"contributor_qq":"999"`)) {
		t.Fatalf("admin detail missing contributor_qq: %s", e.Data)
	}
	e = expectOK(t, get(srv, "app_detail", "id=2&include_inactive=1", map[string]string{"Authorization": "Bearer " + admin}))
	if !bytes.Contains(e.Data, []byte(`"id":2`)) {
		t.Fatalf("admin should view inactive detail: %s", e.Data)
	}
}

func TestBannersTopLevelArray(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddApp(store.App{ID: 5, Name: "Linked", IsActive: 1})
	st.AddBanner(store.Banner{ID: 1, Image: "a.png", Title: "A", AppID: ptrInt(5), IsActive: 1})
	st.AddBanner(store.Banner{ID: 2, Image: "b.png", Title: "B", IsActive: 0})
	st.AddBanner(store.Banner{ID: 3, Image: "c.png", Title: "C", IsActive: 1})

	e := expectOK(t, get(srv, "banners", "", nil))
	var rows []map[string]any
	if err := json.Unmarshal(e.Data, &rows); err != nil {
		t.Fatalf("not array: %s", e.Data)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d banners, want 2 active", len(rows))
	}
	if rows[0]["app_name"] != "Linked" || rows[0]["id"].(float64) != 1 {
		t.Fatalf("banner join/order: %s", e.Data)
	}
}

func TestLinkClickRecordsAndRejectsInactive(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddApp(store.App{ID: 1, Name: "App", IsActive: 1})
	active := st.AddPanLink(store.PanLink{AppID: 1, Label: "UC", URL: "https://u", Password: "pw", IsActive: 1})
	inactive := st.AddPanLink(store.PanLink{AppID: 1, Label: "X", URL: "https://x", IsActive: 0})

	e := expectOK(t, post(srv, "link_click", `{"id":`+itoa(active)+`}`, nil))
	var data struct{ URL, Password string }
	_ = json.Unmarshal(e.Data, &data)
	if data.URL != "https://u" || data.Password != "pw" {
		t.Fatalf("click data %+v", data)
	}

	s, _ := st.Stats(t.Context())
	if s.TotalClicks != 1 || s.TotalDownloads != 1 {
		t.Fatalf("click not recorded: clicks=%d downloads=%d", s.TotalClicks, s.TotalDownloads)
	}

	expectErr(t, post(srv, "link_click", `{"id":`+itoa(inactive)+`}`, nil), http.StatusBadRequest, 1, "链接不存在")
	expectErr(t, post(srv, "link_click", `{}`, nil), http.StatusBadRequest, 1, "链接不存在")
}

func TestVersionDefaultsAndStored(t *testing.T) {
	srv, st, _ := setup(t)
	var d struct {
		Version     string   `json:"version"`
		URL         string   `json:"url"`
		UpdateMode  string   `json:"update_mode"`
		ForceUpdate *int     `json:"force_update"`
		SizeMB      *float64 `json:"size_mb"`
		ReleaseDate *string  `json:"release_date"`
	}
	e := expectOK(t, get(srv, "version", "", nil))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Version != "1.0.0" || d.UpdateMode != "internal" || d.ForceUpdate != nil || d.SizeMB != nil || d.ReleaseDate != nil {
		t.Fatalf("defaults wrong: %s", e.Data)
	}

	st.SetSetting("latest_version", `{"version":"2.1.0","url":"https://apk","update_log":"fix","update_mode":"external","force_update":1,"size_mb":12.5,"release_date":"2026-12-01"}`)
	e = expectOK(t, get(srv, "version", "", nil))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Version != "2.1.0" || d.ForceUpdate == nil || *d.ForceUpdate != 1 || d.SizeMB == nil || *d.SizeMB != 12.5 || d.ReleaseDate == nil || *d.ReleaseDate != "2026-12-01" {
		t.Fatalf("stored version wrong: %s", e.Data)
	}
}

func TestAboutConfigGet(t *testing.T) {
	srv, st, _ := setup(t)
	var d map[string]any
	e := expectOK(t, get(srv, "about_config_get", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d["banner_text"] != "风铃分享库 · 官方频道" || d["qq_group"] != "" {
		t.Fatalf("defaults: %s", e.Data)
	}
	st.SetSetting("about_config", `{"qq_group":"123","website":"https://w","banner_text":"X"}`)
	e = expectOK(t, get(srv, "about_config_get", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d["qq_group"] != "123" || d["website"] != "https://w" || d["banner_text"] != "X" || d["banner_sub"] != "最新软件 · 更新通知 · 交流反馈" {
		t.Fatalf("stored about config: %s", e.Data)
	}
}

func TestNoticeGet(t *testing.T) {
	srv, st, _ := setup(t)
	var d struct {
		Content string `json:"content"`
		Mode    string `json:"mode"`
		Enabled int    `json:"enabled"`
	}
	e := expectOK(t, get(srv, "notice_get", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d.Mode != "daily" || d.Enabled != 0 || d.Content != "" {
		t.Fatalf("defaults: %s", e.Data)
	}
	st.SetSetting("notice", `{"content":"hello","mode":"every","enabled":1}`)
	e = expectOK(t, get(srv, "notice_get", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d.Content != "hello" || d.Mode != "every" || d.Enabled != 1 {
		t.Fatalf("stored notice: %s", e.Data)
	}
}

func TestContributorsPublicAndAdmin(t *testing.T) {
	srv, st, _ := setup(t)
	st.AddContributor(store.Contributor{ID: 1, QQ: "123456", Name: "N", Bio: "B"})
	st.AddApp(store.App{ID: 1, Name: "App1", IsActive: 1, ContributorQQ: "123456"})
	st.AddApp(store.App{ID: 2, Name: "App2", IsActive: 0, ContributorQQ: "123456"})
	admin := seedUser(t, st, "admin", "admin")
	user := seedUser(t, st, "user", "user")

	e := expectOK(t, get(srv, "contributors", "", nil))
	if bytes.Contains(e.Data, []byte(`"qq"`)) {
		t.Fatalf("public contributors leaked qq: %s", e.Data)
	}
	var rows []map[string]any
	_ = json.Unmarshal(e.Data, &rows)
	if len(rows) != 1 || rows[0]["avatar"] != "https://q1.qlogo.cn/g?b=qq&nk=123456&s=100" {
		t.Fatalf("public contributor row: %s", e.Data)
	}
	if names := rows[0]["app_names"].([]any); len(names) != 1 || names[0] != "App1" {
		t.Fatalf("app_names should only include active apps: %s", e.Data)
	}

	expectErr(t, get(srv, "contributor_apps", "", nil), http.StatusUnauthorized, 401, "未登录")
	expectErr(t, get(srv, "contributor_apps", "", map[string]string{"Authorization": "Bearer " + user}),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")

	e = expectOK(t, get(srv, "contributor_apps", "", map[string]string{"Authorization": "Bearer " + admin}))
	var adminRows []map[string]any
	_ = json.Unmarshal(e.Data, &adminRows)
	if len(adminRows) != 1 || adminRows[0]["qq"] != "123456" {
		t.Fatalf("admin contributors: %s", e.Data)
	}
}

func TestCrashReportValidationAndInsert(t *testing.T) {
	srv, st, _ := setup(t)
	expectErr(t, post(srv, "crash_report", `{}`, nil), http.StatusBadRequest, 400, "stack 为空")
	expectErr(t, post(srv, "crash_report", `{"stack":""}`, nil), http.StatusBadRequest, 400, "stack 为空")
	expectOK(t, post(srv, "crash_report", `{"stack":"boom","device":"d"}`, nil))
	_ = st
}

func TestHarmReportValidationAndRateLimits(t *testing.T) {
	srv, _, _ := setup(t)
	ip := map[string]string{"X-Real-IP": "10.0.0.1"}
	expectErr(t, post(srv, "harm_report", `{"content":"  "}`, ip), http.StatusBadRequest, 400, "请填写哪里被和谐了")
	expectOK(t, post(srv, "harm_report", `{"content":"被和谐了","app_id":1}`, ip))
	expectErr(t, post(srv, "harm_report", `{"content":"again"}`, ip), http.StatusTooManyRequests, 429, "提交太频繁，请稍后再试")
	other := map[string]string{"X-Real-IP": "10.0.0.2"}
	expectOK(t, post(srv, "harm_report", `{"content":"other ip"}`, other))
}

func TestVideoConfigDefaultsAndClamp(t *testing.T) {
	srv, st, _ := setup(t)
	var d struct {
		Enabled int `json:"enabled"`
		MaxMB   int `json:"max_mb"`
	}
	e := expectOK(t, get(srv, "video_config", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d.Enabled != 1 || d.MaxMB != 100 {
		t.Fatalf("defaults: %s", e.Data)
	}
	st.SetSetting("video_config", `{"enabled":0,"max_mb":9999}`)
	e = expectOK(t, get(srv, "video_config", "", nil))
	_ = json.Unmarshal(e.Data, &d)
	if d.Enabled != 0 || d.MaxMB != 500 {
		t.Fatalf("clamp: %s", e.Data)
	}
}

func TestStatsRequiresAdminAndAggregates(t *testing.T) {
	srv, st, _ := setup(t)
	expectErr(t, get(srv, "stats", "", nil), http.StatusUnauthorized, 401, "未登录")

	user := seedUser(t, st, "user", "user")
	expectErr(t, get(srv, "stats", "", map[string]string{"Authorization": "Bearer " + user}),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")

	admin := seedUser(t, st, "admin", "admin")
	st.AddApp(store.App{ID: 1, Name: "App", IsActive: 1})
	link := st.AddPanLink(store.PanLink{AppID: 1, Label: "UC", URL: "https://u", IsActive: 1})
	expectOK(t, post(srv, "link_click", `{"id":`+itoa(link)+`}`, nil))

	var d struct {
		TotalApps    int64            `json:"total_apps"`
		TotalClicks  int64            `json:"total_clicks"`
		TopLinks     []map[string]any `json:"top_links"`
		TopApps      []map[string]any `json:"top_apps"`
		TopAppsToday []map[string]any `json:"top_apps_today"`
	}
	e := expectOK(t, get(srv, "stats", "", map[string]string{"Authorization": "Bearer " + admin}))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.TotalApps != 1 || d.TotalClicks != 1 {
		t.Fatalf("counts: %s", e.Data)
	}
	if len(d.TopLinks) != 1 || len(d.TopApps) != 1 || len(d.TopAppsToday) != 1 {
		t.Fatalf("top lists: %s", e.Data)
	}
	if d.TopApps[0]["name"] != "App" {
		t.Fatalf("top app name: %s", e.Data)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

type commentItem struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	Rating    *int64 `json:"rating"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	AppID     int64  `json:"app_id"`
	AppName   string `json:"app_name"`
	IsDeleted int64  `json:"is_deleted"`
}

type commentPage struct {
	List  []commentItem `json:"list"`
	Total int64         `json:"total"`
	Avg   float64       `json:"avg_rating"`
	My    *commentItem  `json:"my_comment"`
}

type adminCommentPage struct {
	List     []commentItem `json:"list"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

func mustUserID(t *testing.T, st *store.Memory, username string) int64 {
	t.Helper()
	u, err := st.FindUserByLogin(t.Context(), username)
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestCommentsList(t *testing.T) {
	srv, st, _ := setup(t)
	seedUser(t, st, "alice", "user")
	seedUser(t, st, "bob", "user")
	seedUser(t, st, "root", "admin")
	alice, bob := mustUserID(t, st, "alice"), mustUserID(t, st, "bob")
	appID := st.AddApp(store.App{Name: "A", IsActive: 1})
	five := int64(5)
	aliceComment := st.AddComment(store.Comment{AppID: appID, UserID: alice, Content: "great", Rating: &five})
	st.AddComment(store.Comment{AppID: appID, UserID: bob, Content: "meh"})
	st.AddComment(store.Comment{AppID: 999, UserID: bob, Content: "another app"})
	q := "app_id=" + strconv.Itoa(int(appID))

	// anonymous: no my_comment, newest first, avg ignores the unrated row
	var d commentPage
	if err := json.Unmarshal(expectOK(t, get(srv, "comments", q, nil)).Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || len(d.List) != 2 || d.Avg != 5 || d.My != nil {
		t.Fatalf("anonymous comments: %+v", d)
	}
	if d.List[0].Content != "meh" || d.List[1].ID != aliceComment {
		t.Fatalf("newest first: %+v", d.List)
	}
	if d.List[0].Nickname != "bob" || d.List[0].Rating != nil {
		t.Fatalf("nickname fallback / nil rating: %+v", d.List[0])
	}

	// logged in: my_comment + page/page_size
	if err := json.Unmarshal(expectOK(t, get(srv, "comments", q+"&page=2&page_size=1",
		map[string]string{"Authorization": "Bearer tok-alice"})).Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || len(d.List) != 1 || d.List[0].ID != aliceComment || d.My == nil || d.My.ID != aliceComment {
		t.Fatalf("logged-in comments: %+v", d)
	}

	expectErr(t, get(srv, "comments", "", nil), http.StatusBadRequest, 1, "参数错误")

	// admin list: includes soft-deleted rows and the app name
	expectErr(t, get(srv, "comment_admin_list", "", nil), http.StatusUnauthorized, 401, "未登录")
	expectErr(t, get(srv, "comment_admin_list", "", map[string]string{"Authorization": "Bearer tok-bob"}),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")

	admin := map[string]string{"Authorization": "Bearer tok-root"}
	var page adminCommentPage
	if err := json.Unmarshal(expectOK(t, get(srv, "comment_admin_list", "", admin)).Data, &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.List) != 3 || page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("admin list: %+v", page)
	}
	byID := map[int64]commentItem{}
	for _, row := range page.List {
		byID[row.ID] = row
	}
	if byID[aliceComment].AppName != "A" || byID[aliceComment].IsDeleted != 0 {
		t.Fatalf("admin row: %+v", byID[aliceComment])
	}
	if err := json.Unmarshal(expectOK(t, get(srv, "comment_admin_list", "keyword=meh", admin)).Data, &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.List[0].Content != "meh" {
		t.Fatalf("admin keyword filter: %+v", page)
	}
	if err := json.Unmarshal(expectOK(t, get(srv, "comment_admin_list", "app_id=999", admin)).Data, &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.List[0].AppName != "" {
		t.Fatalf("admin app filter / orphan app name: %+v", page)
	}

	// soft delete: hidden from the public list, kept in the admin list
	if err := st.DeleteComment(t.Context(), aliceComment); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(expectOK(t, get(srv, "comments", q, nil)).Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 1 || d.Avg != 0 || len(d.List) != 1 {
		t.Fatalf("deleted comment still listed: %+v", d)
	}
	if err := json.Unmarshal(expectOK(t, get(srv, "comment_admin_list", "", admin)).Data, &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || page.List[2].ID != aliceComment || page.List[2].IsDeleted != 1 {
		t.Fatalf("admin list after delete: %+v", page.List)
	}
}
