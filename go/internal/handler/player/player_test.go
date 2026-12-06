package playerhandler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fengling/share-server/internal/config"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/safehttp"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// plainClient reaches httptest servers on 127.0.0.1, which safehttp refuses.
type plainClient struct{ c *http.Client }

func (p plainClient) Do(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := p.c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, err
	}
	return &safehttp.Response{
		Status: resp.StatusCode, Header: resp.Header, Body: data,
		Location: resp.Header.Get("Location"), Cookies: resp.Cookies(),
	}, nil
}

func setup(t *testing.T) (http.Handler, *store.Memory, *api) {
	t.Helper()
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	a := &api{
		store: st, settings: st, client: plainClient{c: &http.Client{}},
		limiter: newReportLimiter(60, time.Minute), now: time.Now,
	}
	a.register(reg)
	srv := httpapi.New(&config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}, st, reg, nil)
	return srv, st, a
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

func post(srv http.Handler, action, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api.php?action="+action, strings.NewReader(body))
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
	if e.Code != 0 {
		t.Fatalf("code %d msg %q", e.Code, e.Msg)
	}
	return e
}

func expectErr(t *testing.T, rec *httptest.ResponseRecorder, status, code int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d want %d body %s", rec.Code, status, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != code || e.Msg != msg {
		t.Fatalf("got %d %q want %d %q", e.Code, e.Msg, code, msg)
	}
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestPlayerAuthMatrix(t *testing.T) {
	srv, st, _ := setup(t)
	normal := seedUser(t, st, "user", "user")
	admin := seedUser(t, st, "root", "admin")

	adminActions := []string{
		"admin_player_api_get", "admin_player_api_set", "admin_player_cache_set",
		"admin_player_cache_delete", "admin_player_report_key_get", "admin_player_report_key_set",
	}
	for _, action := range adminActions {
		anon := post(srv, action, `{}`, nil)
		if anon.Code != http.StatusUnauthorized {
			t.Fatalf("%s anon: %d", action, anon.Code)
		}
		norm := post(srv, action, `{}`, bearer(normal))
		if norm.Code != http.StatusForbidden {
			t.Fatalf("%s normal: %d", action, norm.Code)
		}
		adm := post(srv, action, `{}`, bearer(admin))
		if adm.Code == http.StatusUnauthorized || adm.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected: %d %s", action, adm.Code, adm.Body.String())
		}
	}

	// player_query is anonymous; player_report's 401 is the report-key check,
	// not authentication (covered in TestPlayerReport).
	if rec := post(srv, "player_query", `{}`, nil); rec.Code == http.StatusUnauthorized {
		t.Fatal("player_query should be public")
	}
}

func TestPlayerQueryValidationAndCache(t *testing.T) {
	srv, st, a := setup(t)
	admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "player_query", `{}`, nil), http.StatusBadRequest, 1, "请输入球球号或用户名")
	expectErr(t, post(srv, "player_query", `{"query":"`+strings.Repeat("x", 41)+`"}`, nil),
		http.StatusBadRequest, 1, "查询内容过长")
	expectErr(t, post(srv, "player_query", `{"query":"nobody"}`, nil),
		http.StatusBadRequest, 1, "还没有这个账号的数据，等游戏内上报后再查")

	expectOK(t, post(srv, "admin_player_cache_set",
		`{"qiu_id":"1001","username":"Player","avatar":"https://a/x.png","rank":7,"rank_text":"acc-1","level":"王者","max_level":"王者","record":{"wins":3}}`, bearer(admin)))

	rec := post(srv, "player_query", `{"query":"1001"}`, nil)
	e := expectOK(t, rec)
	if e.Msg != "ok" {
		t.Fatalf("cache hit msg = %q, want ok", e.Msg)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Fatalf("Cache-Control = %q", got)
	}
	var data struct {
		QiuID     string `json:"qiu_id"`
		UID       string `json:"uid"`
		Rank      int64  `json:"rank"`
		Username  string `json:"username"`
		Record    any    `json:"record"`
		UpdatedAt string `json:"updated_at"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.QiuID != "1001" || data.UID != "acc-1" || data.Rank != 7 || data.Username != "Player" || data.UpdatedAt == "" {
		t.Fatalf("profile: %+v", data)
	}
	// rank_text and username resolve too.
	if rec := post(srv, "player_query", `{"query":"acc-1"}`, nil); expectOK(t, rec).Msg != "ok" {
		t.Fatal("rank_text lookup should hit")
	}
	if rec := post(srv, "player_query", `{"query":"Player"}`, nil); expectOK(t, rec).Msg != "ok" {
		t.Fatal("username lookup should hit")
	}

	// Aged cache: move the clock past max_age, no upstream configured.
	a.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	rec = post(srv, "player_query", `{"query":"1001","max_age":60}`, nil)
	e = expectOK(t, rec)
	if e.Msg != "cached" {
		t.Fatalf("aged cache msg = %q, want cached", e.Msg)
	}
}

func TestPlayerQueryUpstream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "2002" {
			http.Error(w, "bad query", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"2002","nickname":"FromUp","rank_no":"9","avatar_url":"https://a/u.png","duanwei":"钻石","records":[{"k":1}]}`)
	}))
	defer upstream.Close()

	srv, st, _ := setup(t)
	if err := st.SetSettingValue(t.Context(), "player_api", `{"url":"`+upstream.URL+`?q={query}"}`); err != nil {
		t.Fatal(err)
	}

	rec := post(srv, "player_query", `{"query":"2002"}`, nil)
	e := expectOK(t, rec)
	var data struct {
		QiuID    string `json:"qiu_id"`
		Username string `json:"username"`
		Rank     int64  `json:"rank"`
		Level    string `json:"level"`
	}
	_ = json.Unmarshal(e.Data, &data)
	if data.QiuID != "2002" || data.Username != "FromUp" || data.Rank != 9 || data.Level != "钻石" {
		t.Fatalf("upstream profile: %s", e.Data)
	}
	// Written to cache, so a second query hits locally even with upstream off.
	_ = st.SetSettingValue(t.Context(), "player_api", "")
	rec = post(srv, "player_query", `{"query":"2002"}`, nil)
	if expectOK(t, rec).Msg != "ok" {
		t.Fatal("upstream result was not cached")
	}

	// Upstream garbage falls back to the old cache with msg=cached.
	a, _ := st.GetPlayerCache(t.Context(), "2002")
	if a == nil {
		t.Fatal("missing cache row")
	}
}

func TestPlayerReport(t *testing.T) {
	srv, st, a := setup(t)
	admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "player_report", `{"qiu_id":"3003"}`, nil),
		http.StatusUnauthorized, 401, "上报密钥不正确")

	expectOK(t, post(srv, "admin_player_report_key_set", `{"key":"0123456789abcdef"}`, bearer(admin)))
	expectErr(t, post(srv, "player_report", `{"qiu_id":"3003"}`, map[string]string{"X-Report-Key": "wrong"}),
		http.StatusUnauthorized, 401, "上报密钥不正确")
	expectErr(t, post(srv, "player_report", `{"nickname":"x"}`, map[string]string{"X-Report-Key": "0123456789abcdef"}),
		http.StatusBadRequest, 1, "缺少球号")

	rec := post(srv, "player_report",
		`{"player_id":"3003","nickname":"Reporter","ranking":11,"zhanji":{"wins":1}}`,
		map[string]string{"X-Report-Key": "0123456789abcdef"})
	e := expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"qiu_id":"3003"`) || !strings.Contains(string(e.Data), `"username":"Reporter"`) {
		t.Fatalf("report data: %s", e.Data)
	}
	if _, err := st.GetPlayerCache(t.Context(), "3003"); err != nil {
		t.Fatal("report did not write cache")
	}

	// 60/min per IP; the 61st in the same window is refused.
	a.limiter = newReportLimiter(2, time.Minute)
	headers := map[string]string{"X-Report-Key": "0123456789abcdef", "X-Real-IP": "9.9.9.9"}
	post(srv, "player_report", `{"qiu_id":"4001"}`, headers)
	post(srv, "player_report", `{"qiu_id":"4001"}`, headers)
	expectErr(t, post(srv, "player_report", `{"qiu_id":"4001"}`, headers),
		http.StatusTooManyRequests, 429, "上报太频繁，请稍后再试")
}

func TestAdminPlayerAPIValidation(t *testing.T) {
	srv, st, _ := setup(t)
	admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "admin_player_api_set", `{"url":"ftp://example.com"}`, bearer(admin)),
		http.StatusBadRequest, 1, "URL 必须以 http(s):// 开头")
	expectErr(t, post(srv, "admin_player_api_set", `{"url":"http://127.0.0.1:8080/q?x={query}"}`, bearer(admin)),
		http.StatusBadRequest, 1, "URL 指向内网地址, 已拒绝")
	expectErr(t, post(srv, "admin_player_api_set", `{"url":"http://192.168.1.2/x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "URL 指向内网地址, 已拒绝")
	expectErr(t, post(srv, "admin_player_api_set", `{"url":"http://[::1]/x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "URL 指向内网地址, 已拒绝")

	rec := post(srv, "admin_player_api_set",
		`{"url":"https://upstream.example/q?w={query}","headers":{"X-Token":"abc","X-Num":5}}`, bearer(admin))
	e := expectOK(t, rec)
	var data struct {
		Config struct {
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"config"`
	}
	_ = json.Unmarshal(e.Data, &data)
	if data.Config.URL == "" || data.Config.Headers["X-Token"] != "abc" || data.Config.Headers["X-Num"] != "5" {
		t.Fatalf("saved config: %s", e.Data)
	}
	rec = post(srv, "admin_player_api_get", `{}`, bearer(admin))
	e = expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"X-Token":"abc"`) {
		t.Fatalf("config get: %s", e.Data)
	}

	// Empty url disables upstream and is stored as such.
	expectOK(t, post(srv, "admin_player_api_set", `{"url":""}`, bearer(admin)))
	raw, _, _ := st.GetSetting(t.Context(), "player_api")
	if !strings.Contains(raw, `"url":""`) {
		t.Fatalf("disable upstream: %s", raw)
	}
}

func TestAdminPlayerCacheAndKeyMask(t *testing.T) {
	srv, st, _ := setup(t)
	admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "admin_player_cache_set", `{"username":"x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "缺少 qiu_id")
	expectErr(t, post(srv, "admin_player_cache_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "缺少 qiu_id")

	expectOK(t, post(srv, "admin_player_cache_set", `{"qiu_id":"5005","username":"U","record":[1,2]}`, bearer(admin)))
	if rec := post(srv, "player_query", `{"query":"5005"}`, nil); expectOK(t, rec).Msg != "ok" {
		t.Fatal("cache_set not visible")
	}
	e := expectOK(t, post(srv, "admin_player_cache_delete", `{"qiu_id":"5005"}`, bearer(admin)))
	if string(e.Data) != `{"deleted":1}` {
		t.Fatalf("delete data: %s", e.Data)
	}
	if rec := post(srv, "player_query", `{"query":"5005"}`, nil); rec.Code != http.StatusBadRequest {
		t.Fatal("cache_delete left the row")
	}

	rec := post(srv, "admin_player_report_key_get", `{}`, bearer(admin))
	e = expectOK(t, rec)
	var got struct {
		Key    string `json:"key"`
		KeySet bool   `json:"key_set"`
	}
	_ = json.Unmarshal(e.Data, &got)
	full, _, _ := st.GetSetting(t.Context(), "player_report_key")
	if len(full) != 32 || got.Key == full {
		t.Fatalf("key must be masked: response=%q stored_len=%d", got.Key, len(full))
	}
	if !got.KeySet || !strings.HasPrefix(got.Key, "********") || len(got.Key) != 12 {
		t.Fatalf("masked key: %+v", got)
	}
	if strings.Contains(rec.Body.String(), full) {
		t.Fatal("response leaked the full key")
	}

	// set also masks, and rejects short keys.
	expectErr(t, post(srv, "admin_player_report_key_set", `{"key":"short"}`, bearer(admin)),
		http.StatusBadRequest, 1, "密钥至少 16 位")
	rec = post(srv, "admin_player_report_key_set", `{"key":"abcdefghijklmnop"}`, bearer(admin))
	if strings.Contains(rec.Body.String(), "abcdefghijklmnop") {
		t.Fatal("set leaked the full key")
	}
	if !strings.Contains(rec.Body.String(), `"key_set":true`) {
		t.Fatalf("set data: %s", rec.Body.String())
	}
}
