package pmhandler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	pmhandler "github.com/fengling/share-server/internal/handler/pm"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/notify"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setup(t *testing.T, notifyURL, notifyToken string) (*httpapi.Server, *store.Memory) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	var n *notify.Notifier
	if notifyURL != "" {
		n = notify.New(notifyURL, notifyToken, nil)
	}
	pmhandler.Register(reg, st, n, "")
	return httpapi.New(cfg, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username, role, nickname string) (int64, string) {
	t.Helper()
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: "x", Nickname: nickname,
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

func TestPMRegistry(t *testing.T) {
	_, _ = setup(t, "", "")
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	pmhandler.Register(reg, st, nil, "")
	impl, total := reg.Stats()
	if total != 135 || impl != 5 {
		t.Fatalf("impl/total = %d/%d, want 5/135", impl, total)
	}
}

func TestPMConversations(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "")
	carol, _ := seedUser(t, st, "carol", "user", "Carol")
	st.AddConversation(alice, bob, 1)
	st.AddConversation(alice, carol, 2)
	st.AddPMMessage(store.PMMessage{ID: 1, ConvID: 1, FromUser: bob, ToUser: alice, Content: "hi"})
	st.AddPMMessage(store.PMMessage{ID: 2, ConvID: 1, FromUser: alice, ToUser: bob, Content: "yo"})
	st.AddPMMessage(store.PMMessage{ID: 3, ConvID: 2, FromUser: carol, ToUser: alice, Content: "hello"})

	expectErr(t, get(srv, "pm_conversations", "", nil), http.StatusUnauthorized, 401, "登录已失效")
	e := expectOK(t, get(srv, "pm_conversations", "", bearer(token)))
	var data struct {
		List []struct {
			ConvID int64 `json:"conv_id"`
			User   struct {
				ID       int64  `json:"id"`
				Nickname string `json:"nickname"`
			} `json:"user"`
			Last *struct {
				ID      int64  `json:"id"`
				Content string `json:"content"`
				Mine    int64  `json:"mine"`
			} `json:"last"`
			LastTime    string `json:"last_time"`
			Unread      int64  `json:"unread"`
			FirstUnread int64  `json:"first_unread_id"`
		} `json:"list"`
		TotalUnread int64 `json:"total_unread"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.List) != 2 || data.List[0].ConvID != 2 || data.List[1].ConvID != 1 {
		t.Fatalf("conversation order: %s", e.Data)
	}
	if data.TotalUnread != 2 || data.List[0].Unread != 1 || data.List[0].FirstUnread != 3 {
		t.Fatalf("unread: %s", e.Data)
	}
	if data.List[0].Last == nil || data.List[0].Last.ID != 3 || data.List[0].Last.Mine != 0 {
		t.Fatalf("last message: %s", e.Data)
	}
	if data.List[1].User.Nickname != "bob" || data.List[1].Last == nil || data.List[1].Last.Content != "yo" || data.List[1].Last.Mine != 1 {
		t.Fatalf("other/nickname fallback: %s", e.Data)
	}
}

func TestPMMessagesEmptyAndAccess(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	carol, _ := seedUser(t, st, "carol", "user", "Carol")
	st.AddConversation(alice, bob, 10)

	e := expectOK(t, get(srv, "pm_messages", "", bearer(token)))
	var empty map[string]any
	if err := json.Unmarshal(e.Data, &empty); err != nil {
		t.Fatal(err)
	}
	if empty["conv_id"].(float64) != 0 || empty["other"] != nil {
		t.Fatalf("empty conversation shape: %s", e.Data)
	}
	if l := empty["list"].([]any); len(l) != 0 {
		t.Fatalf("empty list: %s", e.Data)
	}

	// user_id finds the existing conversation, it does not create one.
	e = expectOK(t, get(srv, "pm_messages", "user_id="+itoa(bob), bearer(token)))
	if !strings.Contains(string(e.Data), `"conv_id":10`) {
		t.Fatalf("lookup by user_id: %s", e.Data)
	}
	// A user with no conversation yields the empty success, not an error.
	e = expectOK(t, get(srv, "pm_messages", "user_id="+itoa(carol), bearer(token)))
	if !strings.Contains(string(e.Data), `"conv_id":0`) {
		t.Fatalf("no conversation should be empty: %s", e.Data)
	}
	expectErr(t, get(srv, "pm_messages", "conv_id=999", bearer(token)), http.StatusBadRequest, 1, "会话不存在")
}

func TestPMMessagesPaginationAndAround(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	st.AddConversation(alice, bob, 1)
	for i := int64(1); i <= 10; i++ {
		from, to := bob, alice
		if i%2 == 0 {
			from, to = alice, bob
		}
		st.AddPMMessage(store.PMMessage{ID: i, ConvID: 1, FromUser: from, ToUser: to,
			Content: "m" + itoa(i), CreatedAt: "2026-01-01 10:00:00"})
	}

	e := expectOK(t, get(srv, "pm_messages", "conv_id=1&limit=3", bearer(token)))
	var page struct {
		List []struct {
			ID int64 `json:"id"`
		} `json:"list"`
		HasMoreBefore int64 `json:"has_more_before"`
		MyID          int64 `json:"my_id"`
	}
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 3 || page.List[0].ID != 8 || page.List[2].ID != 10 || page.HasMoreBefore != 1 {
		t.Fatalf("latest page: %s", e.Data)
	}

	// pm around: only id <= around, latest limit (NOT half before/after).
	e = expectOK(t, get(srv, "pm_messages", "conv_id=1&around_id=5&limit=2", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 2 || page.List[0].ID != 4 || page.List[1].ID != 5 {
		t.Fatalf("pm around semantics: %s", e.Data)
	}

	e = expectOK(t, get(srv, "pm_messages", "conv_id=1&before_id=5&limit=2", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 2 || page.List[0].ID != 3 || page.List[1].ID != 4 {
		t.Fatalf("before page: %s", e.Data)
	}
	e = expectOK(t, get(srv, "pm_messages", "conv_id=1&after_id=5&limit=2", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 2 || page.List[0].ID != 6 || page.List[1].ID != 7 {
		t.Fatalf("after page: %s", e.Data)
	}

	// recalled messages clear their payload but keep the row/mine.
	st.AddPMMessage(store.PMMessage{ID: 11, ConvID: 1, FromUser: bob, ToUser: alice, Content: "gone", IsRecalled: 1})
	e = expectOK(t, get(srv, "pm_messages", "conv_id=1&after_id=10", bearer(token)))
	var recalled struct {
		List []struct {
			IsRecalled int64  `json:"is_recalled"`
			Content    string `json:"content"`
			Mine       int64  `json:"mine"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &recalled); err != nil {
		t.Fatal(err)
	}
	if len(recalled.List) != 1 || recalled.List[0].IsRecalled != 1 || recalled.List[0].Content != "" || recalled.List[0].Mine != 0 {
		t.Fatalf("recalled message: %s", e.Data)
	}
}

func TestPMReadAndRecall(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, bobToken := seedUser(t, st, "bob", "user", "Bob")
	_, adminToken := seedUser(t, st, "root", "admin", "Root")
	st.AddConversation(alice, bob, 1)
	st.AddPMMessage(store.PMMessage{ID: 1, ConvID: 1, FromUser: alice, ToUser: bob, Content: "hi",
		CreatedAt: "2000-01-01 00:00:00"})
	st.AddPMMessage(store.PMMessage{ID: 2, ConvID: 1, FromUser: bob, ToUser: alice, Content: "new"})

	expectErr(t, post(srv, "pm_read", `{"conv_id":0}`, bearer(token)), http.StatusBadRequest, 1, "参数错误")
	e := expectOK(t, post(srv, "pm_read", `{"conv_id":1,"last_id":1}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":1`) {
		t.Fatalf("read: %s", e.Data)
	}
	e = expectOK(t, post(srv, "pm_read", `{"conv_id":1,"last_id":0}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":2`) {
		t.Fatalf("read latest: %s", e.Data)
	}
	e = expectOK(t, post(srv, "pm_read", `{"conv_id":1,"last_id":1}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":2`) {
		t.Fatalf("read must not go backwards: %s", e.Data)
	}

	expectErr(t, post(srv, "pm_recall", `{"id":999}`, bearer(token)), http.StatusBadRequest, 1, "消息不存在")
	expectErr(t, post(srv, "pm_recall", `{"id":1}`, bearer(token)), http.StatusBadRequest, 1, "只能撤回 5 分钟内的消息")
	expectOK(t, post(srv, "pm_recall", `{"id":1}`, bearer(adminToken)))
	expectErr(t, post(srv, "pm_recall", `{"id":1}`, bearer(token)), http.StatusBadRequest, 1, "消息已经撤回了")

	st.AddPMMessage(store.PMMessage{ID: 3, ConvID: 1, FromUser: bob, ToUser: alice, Content: "recent"})
	expectErr(t, post(srv, "pm_recall", `{"id":3}`, bearer(token)), http.StatusForbidden, 403, "没有权限撤回这条消息")
	expectOK(t, post(srv, "pm_recall", `{"id":3}`, bearer(bobToken)))
}
