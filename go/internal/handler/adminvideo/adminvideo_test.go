package adminvideohandler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	adminvideohandler "github.com/fengling/share-server/internal/handler/adminvideo"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setup(t *testing.T) (http.Handler, *store.Memory) {
	t.Helper()
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	adminvideohandler.Register(reg, st, nil)
	return httpapi.New(&config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}, st, reg, nil), st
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

func get(srv http.Handler, action string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api.php?action="+action, nil)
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

func TestAdminVideoAuthMatrix(t *testing.T) {
	srv, st := setup(t)
	normal := seedUser(t, st, "user", "user")
	admin := seedUser(t, st, "root", "admin")
	for _, action := range []string{
		"admin_video_config_get", "admin_video_config_set", "admin_video_usage", "admin_video_clean",
	} {
		if rec := post(srv, action, `{}`, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s anon: %d", action, rec.Code)
		}
		if rec := post(srv, action, `{}`, bearer(normal)); rec.Code != http.StatusForbidden {
			t.Fatalf("%s normal: %d", action, rec.Code)
		}
		if rec := post(srv, action, `{}`, bearer(admin)); rec.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected", action)
		}
	}
}

func TestAdminVideoConfig(t *testing.T) {
	srv, st := setup(t)
	admin := seedUser(t, st, "root", "admin")

	e := expectOK(t, get(srv, "admin_video_config_get", bearer(admin)))
	var cfg struct {
		Enabled      int `json:"enabled"`
		MaxMB        int `json:"max_mb"`
		TotalLimitMB int `json:"total_limit_mb"`
		KeepDays     int `json:"keep_days"`
		AutoClean    int `json:"auto_clean"`
		Usage        struct {
			Count int `json:"count"`
		} `json:"usage"`
		ServerUploadMaxMB int `json:"server_upload_max_mb"`
	}
	if err := json.Unmarshal(e.Data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled != 1 || cfg.MaxMB != 100 || cfg.TotalLimitMB != 600 || cfg.AutoClean != 1 || cfg.Usage.Count != 0 {
		t.Fatalf("defaults: %+v", cfg)
	}

	expectErr(t, post(srv, "admin_video_config_set", `{"max_mb":0}`, bearer(admin)),
		http.StatusBadRequest, 1, "单个视频上限不能小于 1MB")
	expectErr(t, post(srv, "admin_video_config_set", `{"max_mb":501}`, bearer(admin)),
		http.StatusBadRequest, 1, "单个视频不能超过 500MB")
	expectErr(t, post(srv, "admin_video_config_set", `{"total_limit_mb":99}`, bearer(admin)),
		http.StatusBadRequest, 1, "总容量上限不能小于 100MB")
	expectErr(t, post(srv, "admin_video_config_set", `{"total_limit_mb":100001}`, bearer(admin)),
		http.StatusBadRequest, 1, "总容量上限不能超过 100000MB")
	expectErr(t, post(srv, "admin_video_config_set", `{"max_mb":200,"total_limit_mb":150}`, bearer(admin)),
		http.StatusBadRequest, 1, "总容量上限不能小于单个视频上限")
	expectErr(t, post(srv, "admin_video_config_set", `{"keep_days":-1}`, bearer(admin)),
		http.StatusBadRequest, 1, "保留天数不能为负数")
	expectErr(t, post(srv, "admin_video_config_set", `{"keep_days":3651}`, bearer(admin)),
		http.StatusBadRequest, 1, "保留天数不能超过 3650 天")

	e = expectOK(t, post(srv, "admin_video_config_set",
		`{"enabled":0,"max_mb":200,"total_limit_mb":800,"keep_days":7,"auto_clean":0}`, bearer(admin)))
	if err := json.Unmarshal(e.Data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled != 0 || cfg.MaxMB != 200 || cfg.TotalLimitMB != 800 || cfg.KeepDays != 7 || cfg.AutoClean != 0 {
		t.Fatalf("saved: %+v", cfg)
	}
	// config_get reflects the saved values.
	e = expectOK(t, get(srv, "admin_video_config_get", bearer(admin)))
	_ = json.Unmarshal(e.Data, &cfg)
	if cfg.MaxMB != 200 || cfg.KeepDays != 7 {
		t.Fatalf("config_get after set: %+v", cfg)
	}
}

func TestAdminVideoUsageAndClean(t *testing.T) {
	srv, st := setup(t)
	admin := seedUser(t, st, "root", "admin")

	gid := st.AddGroupMessage(store.Message{Content: "a", Video: "https://cdn.example/a.mp4", VideoSize: 200 << 20})
	st.AddPMMessage(store.PMMessage{Content: "b", Video: "https://cdn.example/b.mp4", VideoSize: 10 << 20})

	e := expectOK(t, get(srv, "admin_video_usage", bearer(admin)))
	var usage struct {
		Count      int     `json:"count"`
		TotalBytes int64   `json:"total_bytes"`
		MaxSize    int64   `json:"max_size"`
		MaxSizeID  int64   `json:"max_size_id"`
		TotalMB    float64 `json:"total_mb"`
		MaxMB      float64 `json:"max_mb"`
		Config     struct {
			TotalLimitMB int `json:"total_limit_mb"`
		} `json:"config"`
	}
	if err := json.Unmarshal(e.Data, &usage); err != nil {
		t.Fatal(err)
	}
	if usage.Count != 2 || usage.MaxSizeID != gid || usage.MaxMB != 200 {
		t.Fatalf("usage: %+v", usage)
	}

	expectErr(t, post(srv, "admin_video_clean", `{"mode":"bad"}`, bearer(admin)),
		http.StatusBadRequest, 1, "清理模式不合法")

	// Over-limit cleanup with a 100MB cap removes the 200MB row only.
	expectOK(t, post(srv, "admin_video_config_set", `{"total_limit_mb":100,"max_mb":100}`, bearer(admin)))
	e = expectOK(t, post(srv, "admin_video_clean", `{"mode":"over_limit"}`, bearer(admin)))
	var res struct {
		Deleted int     `json:"deleted"`
		Visited int     `json:"visited"`
		Mode    string  `json:"mode"`
		FreedMB float64 `json:"freed_mb"`
		Usage   struct {
			Count int `json:"count"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(e.Data, &res); err != nil {
		t.Fatal(err)
	}
	if res.Deleted != 1 || res.Visited != 2 || res.Mode != "over_limit" || res.Usage.Count != 1 {
		t.Fatalf("over_limit: %+v", res)
	}
	if res.FreedMB != 200 {
		t.Fatalf("freed_mb: %v", res.FreedMB)
	}
	// The row stays, with the video cleared and the marker appended.
	if n, err := st.CountCleanedVideos(t.Context()); err != nil || n != 1 {
		t.Fatalf("cleaned marker count = %d, err %v", n, err)
	}

	// mode=all clears everything left.
	e = expectOK(t, post(srv, "admin_video_clean", `{"mode":"all"}`, bearer(admin)))
	if err := json.Unmarshal(e.Data, &res); err != nil {
		t.Fatal(err)
	}
	if res.Deleted != 1 || res.Usage.Count != 0 {
		t.Fatalf("clean all: %+v", res)
	}
}
