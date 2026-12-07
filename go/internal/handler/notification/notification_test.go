package notificationhandler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	notificationhandler "github.com/fengling/share-server/internal/handler/notification"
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
	notificationhandler.Register(reg, st)
	return httpapi.New(cfg, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username string) (int64, string) {
	t.Helper()
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: "x", Nickname: username,
		Email: username + "@example.com", EmailVerified: 1, Role: "user", IsActive: 1,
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

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func findNotif(t *testing.T, st *store.Memory, userID int64, title string) store.Notification {
	t.Helper()
	for _, n := range st.NotificationRows() {
		if n.UserID == userID && n.Title == title {
			return n
		}
	}
	t.Fatalf("notification %q for %d not found", title, userID)
	return store.Notification{}
}

func TestNotificationRegistry(t *testing.T) {
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	notificationhandler.Register(reg, st)
	impl, total := reg.Stats()
	if total != 140 || impl != 3 {
		t.Fatalf("impl/total = %d/%d, want 3/140", impl, total)
	}
}

func TestNotificationsList(t *testing.T) {
	srv, st := setup(t)
	alice, token := seedUser(t, st, "alice")
	ctx := t.Context()
	_ = st.PushNotification(ctx, alice, "s1", "body", "system")
	_ = st.PushNotificationLink(ctx, alice, "p1", "body", "pm", "pm:1:2")
	lotteryNotif := findNotif(t, st, alice, "p1")
	_ = st.PushNotification(ctx, alice, "l1", "body", "lottery")
	lottery := findNotif(t, st, alice, "l1")
	_ = st.MarkNotificationsRead(ctx, alice, lottery.ID, false)
	_ = lotteryNotif

	expectErr(t, get(srv, "notifications", "", nil), http.StatusUnauthorized, 401, "登录已失效")
	e := expectOK(t, get(srv, "notifications", "", bearer(token)))
	var d struct {
		List []struct {
			ID     int64  `json:"id"`
			Title  string `json:"title"`
			Type   string `json:"type"`
			Link   string `json:"link"`
			IsRead int64  `json:"is_read"`
		} `json:"list"`
		Total        int            `json:"total"`
		Unread       int            `json:"unread"`
		UnreadByType map[string]int `json:"unread_by_type"`
		Page         int            `json:"page"`
		PageSize     int            `json:"page_size"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 3 || d.Unread != 2 || len(d.List) != 3 || d.Page != 1 || d.PageSize != 20 {
		t.Fatalf("list: %s", e.Data)
	}
	if d.List[0].ID != lottery.ID || d.List[0].IsRead != 1 {
		t.Fatalf("order/read state: %s", e.Data)
	}
	if d.UnreadByType["system"] != 1 || d.UnreadByType["pm"] != 1 || d.UnreadByType["lottery"] != 0 {
		t.Fatalf("unread_by_type: %s", e.Data)
	}

	e = expectOK(t, get(srv, "notifications", "unread_only=1", bearer(token)))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || len(d.List) != 2 || d.Unread != 2 {
		t.Fatalf("unread_only: %s", e.Data)
	}
	e = expectOK(t, get(srv, "notifications", "page=2&page_size=2", bearer(token)))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.List) != 1 || d.Page != 2 || d.PageSize != 2 {
		t.Fatalf("paging: %s", e.Data)
	}
}

func TestNotificationReadAndDeleteOwnership(t *testing.T) {
	srv, st := setup(t)
	alice, token := seedUser(t, st, "alice")
	bob, _ := seedUser(t, st, "bob")
	ctx := t.Context()
	_ = st.PushNotification(ctx, alice, "a1", "body", "system")
	_ = st.PushNotification(ctx, alice, "a2", "body", "system")
	_ = st.PushNotification(ctx, bob, "b1", "body", "system")
	a1 := findNotif(t, st, alice, "a1")
	a2 := findNotif(t, st, alice, "a2")
	b1 := findNotif(t, st, bob, "b1")

	expectErr(t, post(srv, "notification_read", `{}`, bearer(token)), http.StatusBadRequest, 1, "参数错误")
	e := expectOK(t, post(srv, "notification_read", `{"id":`+itoa(a1.ID)+`}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"unread":1`) {
		t.Fatalf("read one: %s", e.Data)
	}
	// Bob's notification is untouched.
	if b := findNotif(t, st, bob, "b1"); b.IsRead != 0 {
		t.Fatal("reading alice's notification changed bob's")
	}
	// Reading bob's id as alice is a no-op but still succeeds.
	e = expectOK(t, post(srv, "notification_read", `{"id":`+itoa(b1.ID)+`}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"unread":1`) {
		t.Fatalf("foreign read should be no-op: %s", e.Data)
	}
	if b := findNotif(t, st, bob, "b1"); b.IsRead != 0 {
		t.Fatal("alice marked bob's notification read")
	}
	e = expectOK(t, post(srv, "notification_read", `{"all":1}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"unread":0`) {
		t.Fatalf("read all: %s", e.Data)
	}
	if a := findNotif(t, st, alice, "a2"); a.IsRead != 1 {
		t.Fatal("read all left a2 unread")
	}

	expectErr(t, post(srv, "notification_delete", `{}`, bearer(token)), http.StatusBadRequest, 1, "参数错误")
	// Deleting another user's notification returns ok but must not delete it.
	expectOK(t, post(srv, "notification_delete", `{"id":`+itoa(b1.ID)+`}`, bearer(token)))
	if b := findNotif(t, st, bob, "b1"); b.ID != b1.ID {
		t.Fatal("alice deleted bob's notification")
	}
	expectOK(t, post(srv, "notification_delete", `{"id":`+itoa(a1.ID)+`}`, bearer(token)))
	if _, _, unread, _, _ := st.ListNotifications(ctx, alice, false, 0, 10); unread != 0 {
		t.Fatal("deleting a read notification changed unread")
	}
	e = expectOK(t, post(srv, "notification_delete", `{"id":`+itoa(a1.ID)+`}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"ok":true`) {
		t.Fatalf("idempotent delete: %s", e.Data)
	}
	_, total, _, _, _ := st.ListNotifications(ctx, alice, false, 0, 10)
	if total != 1 {
		t.Fatalf("alice notifications left = %d, want 1", total)
	}
	_ = a2
}
