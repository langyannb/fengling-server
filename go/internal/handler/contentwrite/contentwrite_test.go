package contentwritehandler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	contentwritehandler "github.com/fengling/share-server/internal/handler/contentwrite"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setup(t *testing.T) (*httpapi.Server, *store.Memory) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	contentwritehandler.Register(reg, st)
	return httpapi.New(cfg, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username, role string) (int64, string) {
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
	return id, token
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
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestContentWriteAuthMatrix(t *testing.T) {
	srv, st := setup(t)
	_, normal := seedUser(t, st, "user", "user")
	_, admin := seedUser(t, st, "root", "admin")
	actions := []string{
		"category_create", "category_update", "category_delete",
		"app_create", "app_update", "app_delete",
		"link_create", "link_update", "link_delete",
		"banner_create", "banner_update", "banner_delete",
		"version_update", "about_config_set", "notice_set",
		"contributor_create", "contributor_update", "contributor_delete",
	}
	for _, action := range actions {
		anon := post(srv, action, `{}`, nil)
		norm := post(srv, action, `{}`, bearer(normal))
		adm := post(srv, action, `{}`, bearer(admin))
		if anon.Code != http.StatusUnauthorized || decode(t, anon).Msg != "未登录" {
			t.Fatalf("%s anon: %d %s", action, anon.Code, anon.Body.String())
		}
		if norm.Code != http.StatusForbidden || decode(t, norm).Msg != "没有权限, 仅管理员可操作" {
			t.Fatalf("%s normal: %d %s", action, norm.Code, norm.Body.String())
		}
		if adm.Code == http.StatusUnauthorized || adm.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected: %d %s", action, adm.Code, adm.Body.String())
		}
	}
}

func TestCategoriesCRUDAndCascade(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()
	parent := st.AddCategory(store.Category{Name: "Parent", Color: "#111", Icon: "i", SortOrder: 3})
	child := st.AddCategory(store.Category{Name: "Child", ParentID: parent})
	appID := st.AddApp(store.App{Name: "A", CategoryID: &parent, IsActive: 1})

	e := expectOK(t, post(srv, "category_create", `{"name":"New","parent_id":`+itoa(parent)+`,"color":"#222"}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create category: %s", e.Data)
	}
	expectErr(t, post(srv, "category_create", `{"name":"Parent"}`, bearer(admin)),
		http.StatusBadRequest, 1, "分类名已存在")
	expectErr(t, post(srv, "category_create", `{"name":"X","parent_id":999}`, bearer(admin)),
		http.StatusBadRequest, 1, "父分类不存在")
	expectErr(t, post(srv, "category_create", `{"name":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "分类名不能为空")

	expectOK(t, post(srv, "category_update", `{"id":`+itoa(parent)+`,"name":"Renamed"}`, bearer(admin)))
	cats, _ := st.ListCategories(ctx)
	for _, cat := range cats {
		if cat.ID == parent && (cat.Color != "#111" || cat.Icon != "i" || cat.SortOrder != 3) {
			t.Fatalf("category update overwrote unsubmitted fields: %+v", cat)
		}
	}
	expectErr(t, post(srv, "category_update", `{"id":`+itoa(parent)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "没有要更新的字段")
	expectErr(t, post(srv, "category_update", `{"id":`+itoa(parent)+`,"parent_id":`+itoa(parent)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "父分类不能是自己")

	expectErr(t, post(srv, "category_delete", `{}`, bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	if cats, _ := st.ListCategories(ctx); len(cats) != 3 {
		t.Fatal("id<=0 deleted a category")
	}
	expectOK(t, post(srv, "category_delete", `{"id":`+itoa(parent)+`}`, bearer(admin)))
	cats, _ = st.ListCategories(ctx)
	for _, cat := range cats {
		if cat.ID == parent {
			t.Fatal("category not deleted")
		}
		if cat.ID == child && cat.ParentID != 0 {
			t.Fatalf("child was not promoted: %+v", cat)
		}
	}
	detail, _ := st.GetAppDetail(ctx, appID, true)
	if detail.CategoryID != nil {
		t.Fatalf("app still references deleted category: %+v", detail.App)
	}
}

func TestAppsCRUDValidationAndCascade(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()
	cat := st.AddCategory(store.Category{Name: "C"})

	e := expectOK(t, post(srv, "app_create",
		`{"name":"App","category_id":`+itoa(cat)+`,"screenshots":"[\"https://img/1\"]","new_flag":1}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create app: %s", e.Data)
	}
	detail, _ := st.GetAppDetail(ctx, created.ID, true)
	if detail.Name != "App" || detail.CategoryID == nil || len(detail.Screenshots) != 1 || detail.NewUntil == nil {
		t.Fatalf("created app: %+v", detail.App)
	}

	expectErr(t, post(srv, "app_create", `{"name":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "软件名不能为空")
	expectErr(t, post(srv, "app_create", `{"name":"X","category_id":999}`, bearer(admin)),
		http.StatusBadRequest, 1, "分类不存在")
	expectErr(t, post(srv, "app_create", `{"name":"X","screenshots":"not-json"}`, bearer(admin)),
		http.StatusBadRequest, 1, "介绍图片格式不正确")
	expectErr(t, post(srv, "app_create", `{"name":"X","screenshots":"[1,2]"}`, bearer(admin)),
		http.StatusBadRequest, 1, "介绍图片格式不正确")
	big := make([]string, 21)
	for i := range big {
		big[i] = "https://img/" + itoa(int64(i))
	}
	bigJSON, _ := json.Marshal(big)
	expectErr(t, post(srv, "app_create", `{"name":"X","screenshots":`+strconv.Quote(string(bigJSON))+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "介绍图片最多 20 张")

	// Update only the submitted field.
	expectOK(t, post(srv, "app_update", `{"id":`+itoa(created.ID)+`,"name":"Renamed"}`, bearer(admin)))
	detail, _ = st.GetAppDetail(ctx, created.ID, true)
	if detail.Name != "Renamed" || detail.Icon != "" || detail.Version != "" ||
		detail.CategoryID == nil || *detail.CategoryID != cat || len(detail.Screenshots) != 1 {
		t.Fatalf("app update overwrote fields: %+v", detail.App)
	}
	expectOK(t, post(srv, "app_update",
		`{"id":`+itoa(created.ID)+`,"category_id":0,"description":"","screenshots":"","release_date":"","new_flag":0}`, bearer(admin)))
	detail, _ = st.GetAppDetail(ctx, created.ID, true)
	if detail.CategoryID != nil || detail.Description == nil || *detail.Description != "" ||
		len(detail.Screenshots) != 0 || detail.ReleaseDate != "" || detail.NewUntil != nil {
		t.Fatalf("app explicit clears: %+v", detail.App)
	}
	expectErr(t, post(srv, "app_update", `{"id":`+itoa(created.ID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "没有要更新的字段")

	// Cascade: links + clicks, child pack, banner app_id.
	appID := st.AddApp(store.App{Name: "Delete", IsActive: 1})
	linkID := st.AddPanLink(store.PanLink{AppID: appID, URL: "https://u", IsActive: 1})
	if _, err := st.ClickLink(ctx, linkID, "ip", "ua", ""); err != nil {
		t.Fatal(err)
	}
	child := st.AddApp(store.App{Name: "Child", PackID: &appID, IsActive: 1})
	bannerID := st.AddBanner(store.Banner{Image: "i", AppID: &appID, IsActive: 1})
	expectErr(t, post(srv, "app_delete", `{}`, bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	if _, err := st.GetAppDetail(ctx, appID, true); err != nil {
		t.Fatal("id<=0 deleted app")
	}
	expectOK(t, post(srv, "app_delete", `{"id":`+itoa(appID)+`}`, bearer(admin)))
	if _, err := st.GetAppDetail(ctx, appID, true); err == nil {
		t.Fatal("app not deleted")
	}
	childDetail, _ := st.GetAppDetail(ctx, child, true)
	if childDetail.PackID != nil {
		t.Fatalf("child pack_id not cleared: %+v", childDetail.App)
	}
	banners, _ := st.ListBanners(ctx)
	for _, b := range banners {
		if b.ID == bannerID && b.AppID != nil {
			t.Fatalf("banner app_id not cleared: %+v", b)
		}
	}
	if stats, _ := st.Stats(ctx); stats.TotalClicks != 0 {
		t.Fatalf("clicks not cleaned: %+v", stats)
	}
}

func TestLinksCRUDAndCascade(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()
	appID := st.AddApp(store.App{Name: "A", IsActive: 1})

	e := expectOK(t, post(srv, "link_create",
		`{"app_id":`+itoa(appID)+`,"url":"https://pan.example/x","pan_type":"quark","label":"Q","password":"abcd"}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create link: %s", e.Data)
	}
	// No (app_id, pan_type) unique constraint in the schema; duplicates are allowed.
	expectOK(t, post(srv, "link_create", `{"app_id":`+itoa(appID)+`,"url":"https://pan.example/y","pan_type":"quark"}`, bearer(admin)))
	detail, _ := st.GetAppDetail(ctx, appID, true)
	if len(detail.PanLinks) != 2 {
		t.Fatalf("duplicate link should be allowed: %+v", detail.PanLinks)
	}

	expectErr(t, post(srv, "link_create", `{"app_id":999,"url":"https://x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "软件不存在")
	expectErr(t, post(srv, "link_create", `{"app_id":`+itoa(appID)+`,"url":"ftp://x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "链接地址格式不正确")
	expectErr(t, post(srv, "link_create", `{"app_id":`+itoa(appID)+`,"url":"https://x","pan_type":"bad"}`, bearer(admin)),
		http.StatusBadRequest, 1, "网盘类型不合法")
	expectErr(t, post(srv, "link_create", `{"app_id":`+itoa(appID)+`,"url":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "链接地址不能为空")

	expectOK(t, post(srv, "link_update", `{"id":`+itoa(created.ID)+`,"label":"New"}`, bearer(admin)))
	detail, _ = st.GetAppDetail(ctx, appID, true)
	if detail.PanLinks[0].Label != "New" || detail.PanLinks[0].URL != "https://pan.example/x" {
		t.Fatalf("link update overwrote fields: %+v", detail.PanLinks)
	}
	expectErr(t, post(srv, "link_update", `{"id":`+itoa(created.ID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "没有要更新的字段")

	if _, err := st.ClickLink(ctx, created.ID, "ip", "", ""); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "link_delete", `{}`, bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	if _, err := st.GetAppDetail(ctx, appID, true); err != nil {
		t.Fatal("id<=0 deleted link")
	}
	expectOK(t, post(srv, "link_delete", `{"id":`+itoa(created.ID)+`}`, bearer(admin)))
	if stats, _ := st.Stats(ctx); stats.TotalClicks != 0 {
		t.Fatalf("link clicks not cleaned: %+v", stats)
	}
}

func TestBannersCRUD(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()
	appID := st.AddApp(store.App{Name: "A", IsActive: 1})

	e := expectOK(t, post(srv, "banner_create",
		`{"image":"https://img/b","title":"T","app_id":`+itoa(appID)+`,"url":"https://x","sort_order":2}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create banner: %s", e.Data)
	}
	expectErr(t, post(srv, "banner_create", `{"title":"X","app_id":999}`, bearer(admin)),
		http.StatusBadRequest, 1, "软件不存在")
	expectErr(t, post(srv, "banner_create", `{"title":"X","url":"ftp://x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "链接地址格式不正确")
	expectErr(t, post(srv, "banner_create", `{"title":"`+strings.Repeat("界", 101)+`"}`, bearer(admin)),
		http.StatusBadRequest, 1, "标题不能超过 100 个字")

	expectOK(t, post(srv, "banner_update", `{"id":`+itoa(created.ID)+`,"title":"New"}`, bearer(admin)))
	banners, _ := st.ListBanners(ctx)
	if banners[0].Title != "New" || banners[0].AppID == nil || *banners[0].AppID != appID || banners[0].SortOrder != 2 {
		t.Fatalf("banner update overwrote fields: %+v", banners[0])
	}
	expectOK(t, post(srv, "banner_update", `{"id":`+itoa(created.ID)+`,"app_id":0}`, bearer(admin)))
	banners, _ = st.ListBanners(ctx)
	if banners[0].AppID != nil {
		t.Fatalf("banner app_id not cleared: %+v", banners[0])
	}
	expectErr(t, post(srv, "banner_update", `{"id":`+itoa(created.ID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "没有要更新的字段")
	expectErr(t, post(srv, "banner_delete", `{}`, bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	expectOK(t, post(srv, "banner_delete", `{"id":`+itoa(created.ID)+`}`, bearer(admin)))
	if banners, _ := st.ListBanners(ctx); len(banners) != 0 {
		t.Fatal("banner not deleted")
	}
}

func TestSettingsWrites(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")

	expectOK(t, post(srv, "version_update",
		`{"version":"2.0.0","url":"https://apk/x","update_log":"log","update_mode":"external","force_update":1,"size_mb":12.5,"release_date":"2026-12-01"}`, bearer(admin)))
	raw, _, _ := st.GetSetting(t.Context(), "latest_version")
	var v map[string]any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	if v["version"] != "2.0.0" || v["force_update"].(float64) != 1 || v["size_mb"].(float64) != 12.5 {
		t.Fatalf("version setting: %s", raw)
	}
	// version_update is a full replace: omitted fields reset to defaults.
	expectOK(t, post(srv, "version_update", `{"version":"2.1.0"}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "latest_version")
	_ = json.Unmarshal([]byte(raw), &v)
	if v["url"] != "" || v["update_log"] != "" || v["update_mode"] != "internal" || v["force_update"].(float64) != 0 {
		t.Fatalf("version full replace: %s", raw)
	}
	expectErr(t, post(srv, "version_update", `{"version":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "版本号不能为空")
	expectErr(t, post(srv, "version_update", `{"version":"1","url":"ftp://x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "下载地址格式不正确")
	expectErr(t, post(srv, "version_update", `{"version":"1","update_mode":"bad"}`, bearer(admin)),
		http.StatusBadRequest, 1, "更新模式不合法")

	apks := `[{"abi":"arm64-v8a","url":"https://apk/arm64.apk","size":21533495,"sha256":"` + strings.Repeat("A", 64) + `"},{"abi":"armeabi-v7a","url":"https://apk/armv7.apk","size":19415603}]`
	expectOK(t, post(srv, "version_update", `{"version":"1.1.30","update_log":"abi","apks":`+apks+`}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "latest_version")
	_ = json.Unmarshal([]byte(raw), &v)
	if v["url"] != "https://apk/arm64.apk" {
		t.Fatalf("apks-only update must fall back url to arm64: %s", raw)
	}
	stored, ok := v["apks"].([]any)
	if !ok || len(stored) != 2 {
		t.Fatalf("apks not stored: %s", raw)
	}
	if got := stored[0].(map[string]any)["sha256"]; got != strings.Repeat("a", 64) {
		t.Fatalf("sha256 not normalized: %v", got)
	}
	expectErr(t, post(srv, "version_update", `{"version":"1","apks":[{"abi":"mips","url":"https://a","size":1}]}`, bearer(admin)),
		http.StatusBadRequest, 1, "安装包架构不合法")
	expectErr(t, post(srv, "version_update", `{"version":"1","apks":[{"abi":"arm64-v8a","url":"ftp://a","size":1}]}`, bearer(admin)),
		http.StatusBadRequest, 1, "安装包地址格式不正确")
	expectErr(t, post(srv, "version_update", `{"version":"1","apks":[{"abi":"arm64-v8a","url":"https://a","size":-1}]}`, bearer(admin)),
		http.StatusBadRequest, 1, "安装包大小不合法")
	// 省略 apks 时是整条替换：旧的 apks 必须消失。
	expectOK(t, post(srv, "version_update", `{"version":"1.1.31"}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "latest_version")
	v = map[string]any{}
	_ = json.Unmarshal([]byte(raw), &v)
	if _, ok := v["apks"]; ok {
		t.Fatalf("omitted apks must clear the field: %s", raw)
	}

	expectOK(t, post(srv, "about_config_set", `{"qq_group":"123","website":"https://w"}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "about_config")
	var about map[string]any
	_ = json.Unmarshal([]byte(raw), &about)
	if about["qq_group"] != "123" || about["website"] != "https://w" || about["github"] != "" || about["banner_text"] != "" {
		t.Fatalf("about config replace: %s", raw)
	}
	expectOK(t, post(srv, "about_config_set", `{}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "about_config")
	_ = json.Unmarshal([]byte(raw), &about)
	if about["qq_group"] != "" || about["banner_text"] != "" {
		t.Fatalf("about config clear: %s", raw)
	}

	expectOK(t, post(srv, "notice_set", `{"content":"hello","mode":"every","enabled":1}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "notice")
	var notice map[string]any
	_ = json.Unmarshal([]byte(raw), &notice)
	if notice["content"] != "hello" || notice["mode"] != "every" || notice["enabled"].(float64) != 1 {
		t.Fatalf("notice set: %s", raw)
	}
	expectOK(t, post(srv, "notice_set", `{}`, bearer(admin)))
	raw, _, _ = st.GetSetting(t.Context(), "notice")
	_ = json.Unmarshal([]byte(raw), &notice)
	if notice["content"] != "" || notice["mode"] != "daily" || notice["enabled"].(float64) != 0 {
		t.Fatalf("notice clear: %s", raw)
	}
}

func TestContributorsCRUDAndDeleteCascade(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()

	e := expectOK(t, post(srv, "contributor_create", `{"qq":"123456","name":"N","bio":"B"}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create contributor: %s", e.Data)
	}
	expectErr(t, post(srv, "contributor_create", `{"qq":"123"}`, bearer(admin)),
		http.StatusBadRequest, 1, "QQ 号格式不正确")
	expectErr(t, post(srv, "contributor_create", `{"qq":"123456"}`, bearer(admin)),
		http.StatusBadRequest, 1, "该 QQ 已在投稿名单中")

	expectOK(t, post(srv, "contributor_update", `{"id":`+itoa(created.ID)+`,"name":"New"}`, bearer(admin)))
	contribs, _ := st.ListContributors(ctx)
	if len(contribs) != 1 || contribs[0].Name != "New" || contribs[0].Bio != "B" {
		t.Fatalf("contributor update overwrote fields: %+v", contribs)
	}
	expectErr(t, post(srv, "contributor_update", `{"id":`+itoa(created.ID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "没有要更新的字段")

	appID := st.AddApp(store.App{Name: "A", IsActive: 1, ContributorQQ: "123456"})
	expectErr(t, post(srv, "contributor_delete", `{}`, bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	if contribs, _ := st.ListContributors(ctx); len(contribs) != 1 {
		t.Fatal("id<=0 deleted contributor")
	}
	expectOK(t, post(srv, "contributor_delete", `{"id":`+itoa(created.ID)+`}`, bearer(admin)))
	if contribs, _ := st.ListContributors(ctx); len(contribs) != 0 {
		t.Fatal("contributor not deleted")
	}
	detail, _ := st.GetAppDetail(ctx, appID, true)
	if detail.ContributorQQ != "" {
		t.Fatalf("app still references deleted contributor: %q", detail.ContributorQQ)
	}
}
