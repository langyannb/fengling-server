package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/fengling/share-server/internal/config"
	authhandler "github.com/fengling/share-server/internal/handler/auth"
	"github.com/fengling/share-server/internal/handler/realtime"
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
	cfg := &config.Config{Store: "memory", CORSOrigins: []string{"https://allowed.example"}, WSURL: "ws://test/ws"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	authhandler.Register(reg, nil)
	realtime.Register(reg, cfg.WSURL)
	return httpapi.New(cfg, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username, password, role string) (*store.User, string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: string(hash), Nickname: username,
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
	u, err := st.FindUserByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return u, token
}

func post(srv http.Handler, action, body string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api.php?action="+action, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func get(srv http.Handler, action string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api.php?action="+action, nil)
	for k, v := range header {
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
		t.Fatalf("response is not JSON: %v body=%s", err, rec.Body.String())
	}
	return e
}

func TestRegistryCoversContract(t *testing.T) {
	reg := httpapi.NewRegistry()
	authhandler.Register(reg, nil)
	realtime.Register(reg, "ws://test/ws")
	impl, total := reg.Stats()
	if total != 140 {
		t.Fatalf("registered %d actions, OpenAPI has 140", total)
	}
	if impl != 8 {
		t.Fatalf("implemented %d actions, want 8 (7 auth + stream)", impl)
	}
	for _, name := range []string{"login", "register", "reset_password", "send_code", "user_me", "logout", "captcha", "stream"} {
		if a := reg.Get(name); a == nil || !a.Implemented {
			t.Fatalf("%s should be implemented", name)
		}
	}
}

func TestSuccessEnvelopeAndUserMe(t *testing.T) {
	srv, st := setup(t)
	u, token := seedUser(t, st, "alice", "secret1", "user")
	rec := get(srv, "user_me", map[string]string{"Authorization": "Bearer " + token})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 0 || e.Msg != "" {
		t.Fatalf("envelope = code %d msg %q, want 0 / empty", e.Code, e.Msg)
	}
	if !bytes.Contains(e.Data, []byte(`"id":`+itoa(u.ID))) {
		t.Fatalf("data missing id: %s", e.Data)
	}
	if got := rec.Header().Get("X-Request-Id"); got == "" {
		t.Fatal("missing X-Request-Id")
	}
}

func TestUnauthorizedWithoutToken(t *testing.T) {
	srv, _ := setup(t)
	rec := get(srv, "user_me", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 401 || e.Msg != "登录已失效" {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"data"`)) {
		t.Fatal("error envelope must not carry data")
	}
}

func TestAdminActionForbiddenForNormalUser(t *testing.T) {
	srv, st := setup(t)
	_, userToken := seedUser(t, st, "bob", "secret1", "user")
	rec := get(srv, "admin_users", map[string]string{"Authorization": "Bearer " + userToken})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 403 || e.Msg != "没有权限, 仅管理员可操作" {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}

	// A real admin passes auth and reaches the 501 stub; that proves auth runs
	// before the not-implemented branch.
	_, adminToken := seedUser(t, st, "root", "secret1", "admin")
	rec = get(srv, "admin_users", map[string]string{"Authorization": "Bearer " + adminToken})
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("admin stub status %d body %s", rec.Code, rec.Body.String())
	}
	if e := decode(t, rec); e.Code != 501 {
		t.Fatalf("stub code %d", e.Code)
	}
}

func TestLoginSuccessAndFailure(t *testing.T) {
	srv, st := setup(t)
	seedUser(t, st, "carol", "secret1", "user")

	rec := post(srv, "login", `{"username":"carol","password":"secret1"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status %d body %s", rec.Code, rec.Body.String())
	}
	var data struct {
		Token string `json:"token"`
		User  struct {
			Username string `json:"username"`
			Email    string `json:"email"`
		} `json:"user"`
	}
	e := decode(t, rec)
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Token) != 64 {
		t.Fatalf("token length %d, want 64 hex", len(data.Token))
	}
	if data.User.Username != "carol" {
		t.Fatalf("user %+v", data.User)
	}

	rec = post(srv, "login", `{"username":"carol","password":"wrong"}`, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad login status %d", rec.Code)
	}
	if e := decode(t, rec); e.Code != 1 || e.Msg != "用户名或密码错误" {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}

	rec = post(srv, "login", `{"username":"carol"}`, nil)
	if e := decode(t, rec); e.Msg != "用户名和密码不能为空" {
		t.Fatalf("msg %q", e.Msg)
	}
}

func TestLoginByEmail(t *testing.T) {
	srv, st := setup(t)
	seedUser(t, st, "dave", "secret1", "user")
	rec := post(srv, "login", `{"username":"dave@example.com","password":"secret1"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestUnknownActionReturns404(t *testing.T) {
	srv, _ := setup(t)
	rec := get(srv, "nope", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	e := decode(t, rec)
	if e.Code != 404 || e.Msg != "未知操作: nope" {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}
}

func TestLogoutReadsOnlyBodyToken(t *testing.T) {
	srv, st := setup(t)
	_, token := seedUser(t, st, "erin", "secret1", "user")

	// Authorization alone must NOT delete the session (contract pitfall 1.7).
	rec := post(srv, "logout", `{}`, map[string]string{"Authorization": "Bearer " + token})
	if rec.Code != http.StatusOK {
		t.Fatalf("logout status %d", rec.Code)
	}
	_ = decode(t, rec)
	if rec := get(srv, "user_me", map[string]string{"Authorization": "Bearer " + token}); rec.Code != http.StatusOK {
		t.Fatalf("session was deleted by header-only logout: %d", rec.Code)
	}

	rec = post(srv, "logout", `{"token":"`+token+`"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout body status %d", rec.Code)
	}
	if rec := get(srv, "user_me", map[string]string{"Authorization": "Bearer " + token}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("session survived body logout: %d", rec.Code)
	}
}

func TestCaptchaShape(t *testing.T) {
	srv, _ := setup(t)
	rec := get(srv, "captcha", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var data struct {
		Token     string `json:"token"`
		Image     string `json:"image"`
		ExpiresIn int    `json:"expires_in"`
	}
	e := decode(t, rec)
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.Token == "" || !strings.HasPrefix(data.Image, "data:image/png;base64,") || data.ExpiresIn != 180 {
		t.Fatalf("bad captcha %+v", data)
	}
}

func TestStreamIsDeprecated(t *testing.T) {
	srv, _ := setup(t)
	rec := get(srv, "stream", nil)
	if rec.Code != http.StatusGone {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 410 || !strings.Contains(e.Msg, "WebSocket") {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}
}

func TestCORSIsAllowlisted(t *testing.T) {
	srv, _ := setup(t)

	req := httptest.NewRequest(http.MethodOptions, "/api.php?action=captcha", nil)
	req.Header.Set("Origin", "https://allowed.example")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://allowed.example" {
		t.Fatalf("ACAO %q", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/api.php?action=captcha", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected ACAO for disallowed origin: %q", got)
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
