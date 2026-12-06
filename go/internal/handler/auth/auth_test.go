package authhandler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/config"
	authhandler "github.com/fengling/share-server/internal/handler/auth"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type fakeSender struct{}

func (fakeSender) SendCode(_, _, _ string) error { return nil }

func setup(t *testing.T) (*httpapi.Server, *store.Memory) {
	t.Helper()
	mem := store.NewMemory()
	return setupWith(t, mem), mem
}

func setupWith(t *testing.T, st store.Store) *httpapi.Server {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	reg := httpapi.NewRegistry()
	authhandler.Register(reg, fakeSender{})
	return httpapi.New(cfg, st, reg, nil)
}

// seedUser creates a user with two live sessions (one via users.token) so a
// password reset has something to invalidate.
func seedUser(t *testing.T, st *store.Memory, email string) (int64, []string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("oldpass1"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: "alice", PasswordHash: string(hash), Nickname: "alice",
		Email: email, EmailVerified: 1, Role: "user", IsActive: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// CreateSession + UpdateUserToken both mint credentials; the token passed to
	// UpdateUserToken is what login returns and also lands in users.token.
	if err := st.UpdateUserToken(t.Context(), id, "tok-one"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(t.Context(), id, "tok-one"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(t.Context(), id, "tok-two"); err != nil {
		t.Fatal(err)
	}
	return id, []string{"tok-one", "tok-two"}
}

func seedCode(t *testing.T, st *store.Memory, email, purpose, code string, expiresAt time.Time) {
	t.Helper()
	if err := st.InsertEmailCode(t.Context(), store.EmailCode{
		Email: email, Code: code, Purpose: purpose, IP: "1.2.3.4", ExpiresAt: expiresAt,
	}); err != nil {
		t.Fatal(err)
	}
}

func post(srv http.Handler, action, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api.php?action="+action, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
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

func expectErr(t *testing.T, rec *httptest.ResponseRecorder, msg string) {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400, body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 1 || e.Msg != msg {
		t.Fatalf("got code %d msg %q, want 1 %q", e.Code, e.Msg, msg)
	}
}

func resetBody(email, code, password string) string {
	b, _ := json.Marshal(map[string]string{"email": email, "code": code, "new_password": password})
	return string(b)
}

func TestResetPasswordSuccessInvalidatesEverySession(t *testing.T) {
	srv, st := setup(t)
	id, tokens := seedUser(t, st, "alice@example.com")
	seedCode(t, st, "alice@example.com", "reset", "123456", time.Now().Add(5*time.Minute))

	rec := post(srv, "reset_password", resetBody("alice@example.com", "123456", "newpass1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 0 || e.Msg != "" || string(e.Data) != "null" {
		t.Fatalf("envelope %+v data=%s", e, e.Data)
	}

	u, err := st.FindUserByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(u.PasswordHash, "newpass1") {
		t.Fatal("new password hash does not verify")
	}
	if auth.CheckPassword(u.PasswordHash, "oldpass1") {
		t.Fatal("old password still verifies")
	}
	for _, tok := range tokens {
		if _, err := st.FindUserByToken(t.Context(), tok); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("token %q still resolves after reset: %v", tok, err)
		}
	}
	if _, err := st.ActiveEmailCode(t.Context(), "alice@example.com", "reset"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("reset code was not consumed: %v", err)
	}

	// The old password no longer logs in; the new one does.
	expectErr(t, post(srv, "login", `{"username":"alice","password":"oldpass1"}`), "用户名或密码错误")
	if rec := post(srv, "login", `{"username":"alice","password":"newpass1"}`); rec.Code != http.StatusOK {
		t.Fatalf("login with new password: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestResetPasswordValidation(t *testing.T) {
	srv, st := setup(t)
	seedUser(t, st, "alice@example.com")
	seedCode(t, st, "alice@example.com", "reset", "123456", time.Now().Add(5*time.Minute))

	expectErr(t, post(srv, "reset_password", resetBody("not-an-email", "123456", "newpass1")), "邮箱格式不正确")
	expectErr(t, post(srv, "reset_password", resetBody("alice@example.com", "123456", "12345")), "密码至少 6 位")
	expectErr(t, post(srv, "reset_password", resetBody("nobody@example.com", "123456", "newpass1")), "该邮箱尚未注册")
}

func TestResetPasswordWrongExpiredAndUsedCodes(t *testing.T) {
	srv, st := setup(t)
	seedUser(t, st, "alice@example.com")

	seedCode(t, st, "alice@example.com", "reset", "123456", time.Now().Add(5*time.Minute))
	expectErr(t, post(srv, "reset_password", resetBody("alice@example.com", "000000", "newpass1")), "验证码错误或已过期")
	active, err := st.ActiveEmailCode(t.Context(), "alice@example.com", "reset")
	if err != nil {
		t.Fatal(err)
	}
	if active.Tries != 1 {
		t.Fatalf("tries after one wrong attempt = %d, want 1", active.Tries)
	}

	// A register-purpose code is not accepted for a password reset.
	seedCode(t, st, "alice@example.com", "register", "111111", time.Now().Add(5*time.Minute))
	expectErr(t, post(srv, "reset_password", resetBody("alice@example.com", "111111", "newpass1")), "验证码错误或已过期")

	// Expired.
	seedCode(t, st, "bob@example.com", "reset", "222222", time.Now().Add(-time.Minute))
	if _, err := st.CreateUser(t.Context(), store.NewUser{
		Username: "bob", PasswordHash: "x", Nickname: "bob", Email: "bob@example.com",
		EmailVerified: 1, Role: "user", IsActive: 1,
	}); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "reset_password", resetBody("bob@example.com", "222222", "newpass1")), "验证码错误或已过期")

	// Already used.
	seedCode(t, st, "carol@example.com", "reset", "333333", time.Now().Add(5*time.Minute))
	if _, err := st.CreateUser(t.Context(), store.NewUser{
		Username: "carol", PasswordHash: "x", Nickname: "carol", Email: "carol@example.com",
		EmailVerified: 1, Role: "user", IsActive: 1,
	}); err != nil {
		t.Fatal(err)
	}
	code, err := st.ActiveEmailCode(t.Context(), "carol@example.com", "reset")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkEmailCodeUsed(t.Context(), code.ID); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "reset_password", resetBody("carol@example.com", "333333", "newpass1")), "验证码错误或已过期")
}

func TestResetPasswordRateLimit(t *testing.T) {
	srv, st := setup(t)
	seedUser(t, st, "alice@example.com")
	seedCode(t, st, "alice@example.com", "reset", "123456", time.Now().Add(5*time.Minute))

	for i := 0; i < 5; i++ {
		expectErr(t, post(srv, "reset_password", resetBody("alice@example.com", "000000", "newpass1")), "验证码错误或已过期")
	}
	// Even the correct code is refused once the window is exhausted.
	expectErr(t, post(srv, "reset_password", resetBody("alice@example.com", "123456", "newpass1")), "验证码错误次数过多, 请重新获取")
	tries, err := st.CountEmailCodeTriesSince(t.Context(), "alice@example.com", "reset", time.Now().Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if tries != 5 {
		t.Fatalf("tries in window = %d, want 5", tries)
	}
}

// brokenResetStore lets the code and password steps fail after the code was
// validated, which is what a rollback has to survive.
type brokenResetStore struct {
	*store.Memory
	err error
}

func (s brokenResetStore) ResetUserPassword(context.Context, int64, string, int64) error {
	return s.err
}

func TestResetPasswordFailureKeepsCodeUsable(t *testing.T) {
	mem := store.NewMemory()
	id, tokens := seedUser(t, mem, "alice@example.com")
	seedCode(t, mem, "alice@example.com", "reset", "123456", time.Now().Add(5*time.Minute))

	srv := setupWith(t, brokenResetStore{Memory: mem, err: errors.New("db down")})
	rec := post(srv, "reset_password", resetBody("alice@example.com", "123456", "newpass1"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}

	// The code was not consumed and no session was touched.
	active, err := mem.ActiveEmailCode(t.Context(), "alice@example.com", "reset")
	if err != nil {
		t.Fatalf("code no longer usable after failed reset: %v", err)
	}
	if active.Used != 0 {
		t.Fatal("code marked used by a failed reset")
	}
	for _, tok := range tokens {
		if _, err := mem.FindUserByToken(t.Context(), tok); err != nil {
			t.Fatalf("session %q lost by a failed reset: %v", tok, err)
		}
	}
	// The store itself also refuses an unknown user without consuming the code.
	if err := mem.ResetUserPassword(t.Context(), 9999, "h", active.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown user = %v, want ErrNotFound", err)
	}
	if _, err := mem.ActiveEmailCode(t.Context(), "alice@example.com", "reset"); err != nil {
		t.Fatalf("code consumed by an unknown-user reset: %v", err)
	}

	// Retrying with the same code against a working store succeeds.
	srv = setupWith(t, mem)
	if rec := post(srv, "reset_password", resetBody("alice@example.com", "123456", "newpass1")); rec.Code != http.StatusOK {
		t.Fatalf("retry status %d body %s", rec.Code, rec.Body.String())
	}
	u, err := mem.FindUserByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(u.PasswordHash, "newpass1") {
		t.Fatal("retry did not change the password")
	}
}
