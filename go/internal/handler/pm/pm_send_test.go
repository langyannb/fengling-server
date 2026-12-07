package pmhandler_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fengling/share-server/internal/store"
)

func TestPMSendValidationAndSuccess(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	admin, adminToken := seedUser(t, st, "root", "admin", "Root")
	st.AddConversation(alice, bob, 5)
	inactive, err := st.CreateUser(t.Context(), store.NewUser{
		Username: "gone", PasswordHash: "x", Nickname: "Gone", Role: "user", IsActive: 0,
	})
	if err != nil {
		t.Fatal(err)
	}

	expectErr(t, post(srv, "pm_send", `{"content":"hi"}`, nil),
		http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "pm_send", `{"content":"hi"}`, bearer(token)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(alice)+`,"content":"hi"}`, bearer(token)),
		http.StatusBadRequest, 1, "不能给自己发私聊")
	expectErr(t, post(srv, "pm_send", `{"conv_id":999,"content":"hi"}`, bearer(token)),
		http.StatusBadRequest, 1, "会话不存在")
	expectErr(t, post(srv, "pm_send", `{"to_user":9999,"content":"hi"}`, bearer(token)),
		http.StatusBadRequest, 1, "对方不存在或已被封禁")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(inactive)+`,"content":"hi"}`, bearer(token)),
		http.StatusBadRequest, 1, "对方不存在或已被封禁")

	until := "2099-01-01 00:00:00"
	st.AddUserMute(alice, 0, &until, "spam")
	rec := post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"hi"}`, bearer(token))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "你已被禁言 (") {
		t.Fatalf("global mute: %d %s", rec.Code, rec.Body.String())
	}
	_, _ = st.DeleteUserMute(t.Context(), alice, 0)

	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`}`, bearer(token)),
		http.StatusBadRequest, 1, "消息内容不能为空")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"`+strings.Repeat("界", 501)+`"}`, bearer(token)),
		http.StatusBadRequest, 1, "消息不能超过 500 个字")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"image":"https://evil/x.png"}`, bearer(token)),
		http.StatusBadRequest, 1, "图片地址不合法")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"video":"https://evil/x.mp4"}`, bearer(token)),
		http.StatusBadRequest, 1, "视频地址不合法")
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"x","video_w":10001}`, bearer(token)),
		http.StatusBadRequest, 1, "视频尺寸参数不合法")

	st.SetSetting("video_config", `{"enabled":0}`)
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"video":"https://fengling.cn-nb2.rains3.com/chat/x.mp4"}`, bearer(token)),
		http.StatusBadRequest, 1, "视频消息功能未开启")
	st.SetSetting("video_config", `{"enabled":1}`)

	e := expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"hello"}`, bearer(token)))
	var sent struct {
		ID      int64  `json:"id"`
		ConvID  int64  `json:"conv_id"`
		Created string `json:"created_at"`
	}
	if err := json.Unmarshal(e.Data, &sent); err != nil {
		t.Fatal(err)
	}
	if sent.ID == 0 || sent.ConvID != 5 || sent.Created == "" {
		t.Fatalf("send response: %s", e.Data)
	}
	conv, _ := st.GetConversation(t.Context(), 5)
	if conv.LastMessageID != sent.ID || conv.LastAt == "" {
		t.Fatalf("conversation last not updated: %+v", conv)
	}
	found := false
	for _, n := range st.NotificationRows() {
		if n.UserID == bob && n.Type == "pm" && strings.Contains(n.Link, "pm:5:"+itoa(sent.ID)) {
			found = true
		}
	}
	if !found {
		t.Fatalf("recipient notification missing: %+v", st.NotificationRows())
	}

	// 2s throttle is global across conversations.
	expectErr(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"fast"}`, bearer(token)),
		http.StatusBadRequest, 1, "发送太快了, 请稍后再试")

	// Admin bypasses the site-wide mute.
	st.AddUserMute(admin, 0, &until, "admin mute")
	expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"admin ok"}`, bearer(adminToken)))
	_, _ = st.DeleteUserMute(t.Context(), admin, 0)
}

func TestPMSendByIdempotencyAndConvID(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	st.AddConversation(alice, bob, 7)
	time.Sleep(2100 * time.Millisecond)

	first := expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"one","client_msg_id":"pm-1"}`, bearer(token)))
	var sent struct {
		ID     int64 `json:"id"`
		ConvID int64 `json:"conv_id"`
	}
	_ = json.Unmarshal(first.Data, &sent)
	second := expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"one","client_msg_id":"pm-1"}`, bearer(token)))
	var again struct {
		ID     int64 `json:"id"`
		ConvID int64 `json:"conv_id"`
	}
	_ = json.Unmarshal(second.Data, &again)
	if sent.ID == 0 || again.ID != sent.ID || again.ConvID != sent.ConvID {
		t.Fatalf("idempotency: first=%+v second=%+v", sent, again)
	}

	time.Sleep(2100 * time.Millisecond)
	e := expectOK(t, post(srv, "pm_send", `{"conv_id":7,"content":"via conv"}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"conv_id":7`) {
		t.Fatalf("send by conv_id: %s", e.Data)
	}
}

func TestPMSendPublishesToWS(t *testing.T) {
	var (
		mu     sync.Mutex
		bodies []string
		tokens []string
	)
	ws := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(raw))
		tokens = append(tokens, r.Header.Get("X-Notify-Token"))
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ws.Close()

	srv, st := setup(t, ws.URL, "secret")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	e := expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"publish me"}`, bearer(token)))
	var sent struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &sent)

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("publish calls = %d, want 1", len(bodies))
	}
	if tokens[0] != "secret" || !strings.Contains(bodies[0], `"kind":"pm"`) ||
		!strings.Contains(bodies[0], `"id":`+itoa(sent.ID)) {
		t.Fatalf("publish body/header = %q / %q", bodies[0], tokens[0])
	}
	_ = alice
}

func TestPMRecallPublishesToWS(t *testing.T) {
	var (
		mu     sync.Mutex
		bodies []string
	)
	ws := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(raw))
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ws.Close()

	srv, st := setup(t, ws.URL, "secret")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	e := expectOK(t, post(srv, "pm_send", `{"to_user":`+itoa(bob)+`,"content":"bye"}`, bearer(token)))
	var sent struct {
		ID     int64 `json:"id"`
		ConvID int   `json:"conv_id"`
	}
	_ = json.Unmarshal(e.Data, &sent)

	mu.Lock()
	bodies = bodies[:0] // drop the send publish, keep only the recall one
	mu.Unlock()
	expectOK(t, post(srv, "pm_recall", `{"id":`+itoa(sent.ID)+`}`, bearer(token)))

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("publish calls = %d, want 1", len(bodies))
	}
	want := `{"kind":"recall","id":` + itoa(sent.ID) + `,"conv_id":` + itoa(int64(sent.ConvID)) + `,"user_id":` + itoa(alice) + `}`
	if bodies[0] != want {
		t.Fatalf("recall publish = %s, want %s", bodies[0], want)
	}
}
