package socialhandler_test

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

func TestSocialReadAndMute(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	for i := int64(1); i <= 7; i++ {
		st.AddGroupMessage(store.Message{ID: i, GroupID: gid, UserID: alice, Content: "m"})
	}

	expectErr(t, post(srv, "social_read", `{"group_id":`+itoa(gid)+`}`, nil),
		http.StatusUnauthorized, 401, "登录已失效")
	e := expectOK(t, post(srv, "social_read", `{"group_id":`+itoa(gid)+`,"last_id":5}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":5`) {
		t.Fatalf("read: %s", e.Data)
	}
	e = expectOK(t, post(srv, "social_read", `{"group_id":`+itoa(gid)+`,"last_id":3}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":5`) {
		t.Fatalf("read must not go backwards: %s", e.Data)
	}
	e = expectOK(t, post(srv, "social_read", `{"group_id":`+itoa(gid)+`}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"last_read_id":7`) {
		t.Fatalf("read latest: %s", e.Data)
	}

	expectErr(t, post(srv, "social_mute_set", `{"group_id":`+itoa(gid)+`,"muted":1}`, nil),
		http.StatusUnauthorized, 401, "登录已失效")
	e = expectOK(t, post(srv, "social_mute_set", `{"group_id":`+itoa(gid)+`,"muted":1}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"muted":1`) {
		t.Fatalf("mute on: %s", e.Data)
	}
	muted, _ := st.MutedGroupIDs(t.Context(), alice)
	if !muted[gid] {
		t.Fatal("mute row missing")
	}
	e = expectOK(t, post(srv, "social_mute_set", `{"group_id":`+itoa(gid)+`,"muted":0}`, bearer(token)))
	if !strings.Contains(string(e.Data), `"muted":0`) {
		t.Fatalf("mute off: %s", e.Data)
	}

	inactive := st.AddGroup(store.Group{Name: "Off", IsActive: 0})
	expectErr(t, post(srv, "social_read", `{"group_id":`+itoa(inactive)+`}`, bearer(token)),
		http.StatusBadRequest, 1, "群组不存在或已停用")
	expectErr(t, post(srv, "social_mute_set", `{"group_id":`+itoa(inactive)+`,"muted":1}`, bearer(token)),
		http.StatusBadRequest, 1, "群组不存在或已停用")
}

func TestSocialGroupJoinLeave(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	admin, adminToken := seedUser(t, st, "root", "admin", "Root")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})

	expectErr(t, post(srv, "social_group_join", `{"group_id":0}`, bearer(token)),
		http.StatusBadRequest, 1, "参数错误")
	e := expectOK(t, post(srv, "social_group_join", `{"group_id":`+itoa(gid)+`}`, bearer(token)))
	var joined struct {
		GroupID     int64 `json:"group_id"`
		Joined      int64 `json:"joined"`
		Already     int64 `json:"already"`
		MemberCount int64 `json:"member_count"`
	}
	if err := json.Unmarshal(e.Data, &joined); err != nil {
		t.Fatal(err)
	}
	if joined.GroupID != gid || joined.Joined != 1 || joined.Already != 0 || joined.MemberCount != 1 {
		t.Fatalf("join: %s", e.Data)
	}
	e = expectOK(t, post(srv, "social_group_join", `{"group_id":`+itoa(gid)+`}`, bearer(token)))
	if err := json.Unmarshal(e.Data, &joined); err != nil {
		t.Fatal(err)
	}
	if joined.Already != 1 || joined.MemberCount != 1 {
		t.Fatalf("second join should be idempotent: %s", e.Data)
	}
	msgs, _ := st.ListMessages(t.Context(), store.MessageQuery{GroupID: gid, Limit: 50})
	if len(msgs) != 1 || msgs[0].MsgType != "system" || !strings.Contains(msgs[0].Content, "加入了群聊") {
		t.Fatalf("join system message: %+v", msgs)
	}

	e = expectOK(t, post(srv, "social_group_join", `{"group_id":`+itoa(gid)+`}`, bearer(adminToken)))
	_ = e
	members, total, _ := st.ListMembers(t.Context(), gid, "", 0, 10)
	if total != 2 || members[0].ID != admin || members[0].GroupRole != "owner" {
		t.Fatalf("admin should join as owner: %+v", members)
	}

	e = expectOK(t, post(srv, "social_group_leave", `{"group_id":`+itoa(gid)+`}`, bearer(token)))
	var left struct {
		Left        int64 `json:"left"`
		MemberCount int64 `json:"member_count"`
	}
	if err := json.Unmarshal(e.Data, &left); err != nil {
		t.Fatal(err)
	}
	if left.Left != 1 || left.MemberCount != 1 {
		t.Fatalf("leave: %s", e.Data)
	}
	expectErr(t, post(srv, "social_group_leave", `{"group_id":`+itoa(gid)+`}`, bearer(token)),
		http.StatusBadRequest, 1, "你还不是群成员")
	_ = alice

	inactive := st.AddGroup(store.Group{Name: "Off", IsActive: 0})
	expectErr(t, post(srv, "social_group_join", `{"group_id":`+itoa(inactive)+`}`, bearer(token)),
		http.StatusBadRequest, 1, "群组不存在或已停用")
	expectErr(t, post(srv, "social_group_leave", `{"group_id":`+itoa(inactive)+`}`, bearer(token)),
		http.StatusBadRequest, 1, "群组不存在或已停用")
}

func TestSocialRecall(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	_, bobToken := seedUser(t, st, "bob", "user", "Bob")
	_, adminToken := seedUser(t, st, "root", "admin", "Root")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	recent := time.Now().Format("2006-01-02 15:04:05")
	old := time.Now().Add(-10 * time.Minute).Format("2006-01-02 15:04:05")
	st.AddGroupMessage(store.Message{ID: 1, GroupID: gid, UserID: alice, Content: "recent", CreatedAt: recent})
	st.AddGroupMessage(store.Message{ID: 2, GroupID: gid, UserID: alice, Content: "old", CreatedAt: old})

	expectErr(t, post(srv, "social_recall", `{"id":1}`, nil), http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "social_recall", `{"id":999}`, bearer(token)), http.StatusBadRequest, 1, "消息不存在")
	expectErr(t, post(srv, "social_recall", `{"id":1}`, bearer(bobToken)), http.StatusForbidden, 403, "没有权限撤回这条消息")
	expectErr(t, post(srv, "social_recall", `{"id":2}`, bearer(token)), http.StatusBadRequest, 1, "只能撤回 5 分钟内的消息")
	expectOK(t, post(srv, "social_recall", `{"id":1}`, bearer(token)))
	expectErr(t, post(srv, "social_recall", `{"id":1}`, bearer(token)), http.StatusBadRequest, 1, "消息已经撤回了")
	expectOK(t, post(srv, "social_recall", `{"id":2}`, bearer(adminToken)))

	rows, _ := st.ListMessages(t.Context(), store.MessageQuery{GroupID: gid, Limit: 10})
	for _, m := range rows {
		if m.ID == 1 && m.IsRecalled != 1 {
			t.Fatal("message 1 not recalled")
		}
	}
}

func TestNoticeAndAllMute(t *testing.T) {
	srv, st := setup(t, "", "")
	_, adminToken := seedUser(t, st, "root", "admin", "Root")
	alice, _ := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	guest, _ := seedUser(t, st, "guest", "user", "Guest")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	st.AddGroupMember(gid, bob, "member", "")
	_ = guest

	expectErr(t, post(srv, "social_group_notice_set", `{"group_id":`+itoa(gid)+`,"notice":"n"}`, nil),
		http.StatusUnauthorized, 401, "未登录")
	userToken := "tok-alice"
	expectErr(t, post(srv, "social_group_notice_set", `{"group_id":`+itoa(gid)+`,"notice":"n"}`, bearer(userToken)),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")
	expectErr(t, post(srv, "social_group_notice_set", `{"group_id":`+itoa(gid)+`,"notice":"`+strings.Repeat("界", 501)+`"}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "公告不能超过 500 个字")

	e := expectOK(t, post(srv, "social_group_notice_set", `{"group_id":`+itoa(gid)+`,"notice":"hello"}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"notified":true`) {
		t.Fatalf("notice: %s", e.Data)
	}
	for _, uid := range []int64{alice, bob} {
		found := false
		for _, n := range st.NotificationRows() {
			if n.UserID == uid && strings.Contains(n.Title, "群公告更新") && n.Link == "notice:"+itoa(gid) {
				found = true
			}
		}
		if !found {
			t.Fatalf("member %d missing notice notification: %+v", uid, st.NotificationRows())
		}
	}
	for _, n := range st.NotificationRows() {
		if n.UserID == guest {
			t.Fatalf("non-member got notice notification: %+v", n)
		}
	}
	e = expectOK(t, post(srv, "social_group_notice_set", `{"group_id":`+itoa(gid)+`,"notice":""}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"notified":false`) {
		t.Fatalf("empty notice: %s", e.Data)
	}

	expectErr(t, post(srv, "social_group_allmute_set", `{"group_id":0,"muted":1}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "social_group_allmute_set", `{"group_id":999,"muted":1}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "群组不存在")
	e = expectOK(t, post(srv, "social_group_allmute_set", `{"group_id":`+itoa(gid)+`,"muted":1}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"all_muted":1`) {
		t.Fatalf("all mute: %s", e.Data)
	}
	g, _ := st.GetGroup(t.Context(), gid)
	if g.AllMuted != 1 {
		t.Fatal("all_muted not saved")
	}
}

func TestAdminUserMuteAndUnmute(t *testing.T) {
	srv, st := setup(t, "", "")
	_, adminToken := seedUser(t, st, "root", "admin", "Root")
	target, targetToken := seedUser(t, st, "target", "user", "Target")
	adminTarget, _ := seedUser(t, st, "boss", "admin", "Boss")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})

	expectErr(t, post(srv, "admin_user_mute", `{"user_id":`+itoa(target)+`}`, bearer(targetToken)),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")
	expectErr(t, post(srv, "admin_user_mute", `{"user_id":999}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "用户不存在")
	expectErr(t, post(srv, "admin_user_mute", `{"user_id":`+itoa(adminTarget)+`}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "不能禁言管理员")
	expectErr(t, post(srv, "admin_user_mute", `{"user_id":`+itoa(target)+`,"reason":"`+strings.Repeat("a", 61)+`"}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "禁言原因不能超过 60 个字")

	e := expectOK(t, post(srv, "admin_user_mute",
		`{"user_id":`+itoa(target)+`,"group_id":`+itoa(gid)+`,"minutes":60,"reason":"spam"}`, bearer(adminToken)))
	var muted struct {
		UserID   int64  `json:"user_id"`
		GroupID  int64  `json:"group_id"`
		UntilAt  string `json:"until_at"`
		LeftText string `json:"left_text"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal(e.Data, &muted); err != nil {
		t.Fatal(err)
	}
	if muted.UserID != target || muted.GroupID != gid || muted.UntilAt == "" ||
		muted.LeftText == "" || muted.Reason != "spam" {
		t.Fatalf("mute: %s", e.Data)
	}
	state, _ := st.UserMuteState(t.Context(), target, gid)
	if state == nil || state.Reason != "spam" {
		t.Fatalf("mute state not saved: %+v", state)
	}
	found := false
	for _, n := range st.NotificationRows() {
		if n.UserID == target && n.Title == "你已被禁言" {
			found = true
		}
	}
	if !found {
		t.Fatal("mute notification missing")
	}

	e = expectOK(t, post(srv, "admin_user_mute", `{"user_id":`+itoa(target)+`,"minutes":0}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"until_at":""`) || !strings.Contains(string(e.Data), `"left_text":"永久"`) {
		t.Fatalf("permanent mute: %s", e.Data)
	}

	expectErr(t, post(srv, "admin_user_unmute", `{"user_id":0}`, bearer(adminToken)),
		http.StatusBadRequest, 1, "参数错误")
	e = expectOK(t, post(srv, "admin_user_unmute", `{"user_id":`+itoa(target)+`}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"removed":1`) {
		t.Fatalf("unmute: %s", e.Data)
	}
	e = expectOK(t, post(srv, "admin_user_unmute", `{"user_id":`+itoa(target)+`}`, bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"removed":0`) {
		t.Fatalf("second unmute: %s", e.Data)
	}
}

func TestSocialSendValidationRateAndQuote(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, aliceToken := seedUser(t, st, "alice", "user", "Alice")
	bob, bobToken := seedUser(t, st, "bob", "user", "Bob")
	_, adminToken := seedUser(t, st, "root", "admin", "Root")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	other := st.AddGroup(store.Group{Name: "Other", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	st.AddGroupMember(other, alice, "member", "")
	_ = bob

	body := func(extra string) string {
		return `{"group_id":` + itoa(gid) + extra + `}`
	}
	expectErr(t, post(srv, "social_send", body(`,"content":"hi"`), nil),
		http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "social_send", body(`,"content":"hi"`), bearer(bobToken)),
		http.StatusForbidden, 403, "请先加入群聊再发言")

	expectErr(t, post(srv, "social_send", body(``), bearer(aliceToken)),
		http.StatusBadRequest, 1, "消息内容不能为空")
	expectErr(t, post(srv, "social_send", body(`,"content":"`+strings.Repeat("界", 501)+`"`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "消息不能超过 500 个字")
	expectErr(t, post(srv, "social_send", body(`,"image":"https://evil/x.png"`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "图片地址不合法")
	expectErr(t, post(srv, "social_send", body(`,"video":"https://evil/x.mp4"`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "视频地址不合法")
	expectErr(t, post(srv, "social_send", body(`,"content":"x","video_w":10001`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "视频尺寸参数不合法")

	st.SetSetting("video_config", `{"enabled":0}`)
	expectErr(t, post(srv, "social_send", body(`,"video":"https://fengling.cn-nb2.rains3.com/chat/x.mp4"`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "视频消息功能未开启")
	st.SetSetting("video_config", `{"enabled":1}`)

	// all-muted blocks non-admin, not admin
	g, _ := st.GetGroup(t.Context(), gid)
	g.AllMuted = 1
	_ = st.SetAllMuted(t.Context(), gid, 1)
	expectErr(t, post(srv, "social_send", body(`,"content":"muted"`), bearer(aliceToken)),
		http.StatusForbidden, 403, "群主已开启全体禁言, 暂时不能发言")
	expectOK(t, post(srv, "social_send", body(`,"content":"admin ok"`), bearer(adminToken)))
	_ = st.SetAllMuted(t.Context(), gid, 0)

	// group mute
	until := "2099-01-01 00:00:00"
	st.AddUserMute(alice, gid, &until, "spam")
	rec := post(srv, "social_send", body(`,"content":"muted"`), bearer(aliceToken))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("muted send status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if !strings.HasPrefix(e.Msg, "你已被禁言 (") || !strings.Contains(e.Msg, "原因: spam") {
		t.Fatalf("mute message: %q", e.Msg)
	}
	_, _ = st.DeleteUserMute(t.Context(), alice, gid)

	// quote outside the group is silently dropped
	outMsg := st.AddGroupMessage(store.Message{ID: 999, GroupID: other, UserID: alice, Content: "other"})
	e = expectOK(t, post(srv, "social_send", body(`,"content":"q","quote_id":`+itoa(outMsg)), bearer(aliceToken)))
	if !strings.Contains(string(e.Data), `"quote_id":0`) {
		t.Fatalf("foreign quote should be dropped: %s", e.Data)
	}

	// 2 second throttle needs a real gap after the previous message.
	time.Sleep(2100 * time.Millisecond)
	expectOK(t, post(srv, "social_send", body(`,"content":"one"`), bearer(aliceToken)))
	expectErr(t, post(srv, "social_send", body(`,"content":"two"`), bearer(aliceToken)),
		http.StatusBadRequest, 1, "发送太快了, 请稍后再试")
}

func TestSocialSendAtNotificationsAndIdempotency(t *testing.T) {
	srv, st := setup(t, "", "")
	admin, adminToken := seedUser(t, st, "root", "admin", "Root")
	alice, aliceToken := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	carol, _ := seedUser(t, st, "carol", "user", "Carol")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	st.AddGroupMember(gid, bob, "member", "")
	_ = admin

	body := func(extra string) string {
		return `{"group_id":` + itoa(gid) + extra + `}`
	}
	// normal message: only members get the merged "new message" notification
	expectOK(t, post(srv, "social_send", body(`,"content":"hello"`), bearer(aliceToken)))
	has := func(uid int64, titlePart string) bool {
		for _, n := range st.NotificationRows() {
			if n.UserID == uid && strings.Contains(n.Title, titlePart) {
				return true
			}
		}
		return false
	}
	if !has(bob, "新消息") {
		t.Fatalf("member bob missing new-message notification: %+v", st.NotificationRows())
	}
	if has(carol, "新消息") || has(admin, "新消息") {
		t.Fatalf("non-members got group notification: %+v", st.NotificationRows())
	}

	// @single: array form, self and non-member filtered out
	time.Sleep(2100 * time.Millisecond)
	e := expectOK(t, post(srv, "social_send",
		body(`,"content":"hey","at":[`+itoa(bob)+`,`+itoa(carol)+`,`+itoa(alice)+`]`), bearer(aliceToken)))
	if !strings.Contains(string(e.Data), `"id":`) {
		t.Fatalf("at send: %s", e.Data)
	}
	mention := false
	for _, n := range st.NotificationRows() {
		if n.UserID == bob && strings.Contains(n.Title, "@了你") && strings.Contains(n.Link, "msg:"+itoa(gid)+":") {
			mention = true
		}
		if n.UserID == carol && strings.Contains(n.Title, "@了你") {
			t.Fatalf("non-member got mention notification: %+v", n)
		}
	}
	if !mention {
		t.Fatalf("bob missing mention notification: %+v", st.NotificationRows())
	}

	// muted member is skipped for normal messages
	st.AddGroupMute(gid, bob)
	before := len(st.NotificationRows())
	time.Sleep(2100 * time.Millisecond)
	expectOK(t, post(srv, "social_send", body(`,"content":"quiet"`), bearer(aliceToken)))
	for _, n := range st.NotificationRows()[before:] {
		if n.UserID == bob && strings.Contains(n.Title, "新消息") {
			t.Fatal("muted member should not get a new-message notification")
		}
	}

	// at_all is admin-only; content @所有人 does not elevate normal users
	time.Sleep(2100 * time.Millisecond)
	e = expectOK(t, post(srv, "social_send", body(`,"content":"@所有人 hi"`), bearer(aliceToken)))
	if !strings.Contains(string(e.Data), `"at_all":0`) {
		t.Fatalf("normal user must not get at_all: %s", e.Data)
	}
	e = expectOK(t, post(srv, "social_send", body(`,"content":"all","at_all":1`), bearer(adminToken)))
	if !strings.Contains(string(e.Data), `"at_all":1`) {
		t.Fatalf("admin at_all: %s", e.Data)
	}
	for _, uid := range []int64{alice, bob} {
		foundAtAll := false
		for _, n := range st.NotificationRows() {
			if n.UserID == uid && strings.Contains(n.Title, "@了所有人") {
				foundAtAll = true
			}
		}
		if !foundAtAll {
			t.Fatalf("member %d missing at_all notification", uid)
		}
	}

	// client_msg_id idempotency
	time.Sleep(2100 * time.Millisecond)
	first := expectOK(t, post(srv, "social_send", body(`,"content":"idem","client_msg_id":"c-1"`), bearer(aliceToken)))
	var sent struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(first.Data, &sent)
	beforeCount := len(st.GroupMessagesSnapshot())
	second := expectOK(t, post(srv, "social_send", body(`,"content":"idem","client_msg_id":"c-1"`), bearer(aliceToken)))
	var sent2 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(second.Data, &sent2)
	if sent.ID == 0 || sent2.ID != sent.ID {
		t.Fatalf("idempotency: first=%d second=%d", sent.ID, sent2.ID)
	}
	if len(st.GroupMessagesSnapshot()) != beforeCount {
		t.Fatal("duplicate client_msg_id created a second message")
	}
}

func TestSocialSendPublishesToWS(t *testing.T) {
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
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	e := expectOK(t, post(srv, "social_send", `{"group_id":`+itoa(gid)+`,"content":"publish me"}`, bearer(token)))
	var sent struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &sent)

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("publish calls = %d, want 1", len(bodies))
	}
	if tokens[0] != "secret" || !strings.Contains(bodies[0], `"kind":"group"`) ||
		!strings.Contains(bodies[0], `"id":`+itoa(sent.ID)) {
		t.Fatalf("publish body/header = %q / %q", bodies[0], tokens[0])
	}
}

func TestSocialRecallPublishesToWS(t *testing.T) {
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
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	e := expectOK(t, post(srv, "social_send", `{"group_id":`+itoa(gid)+`,"content":"bye"}`, bearer(token)))
	var sent struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &sent)

	mu.Lock()
	bodies = bodies[:0] // drop the send publish, keep only the recall one
	mu.Unlock()
	expectOK(t, post(srv, "social_recall", `{"id":`+itoa(sent.ID)+`}`, bearer(token)))

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("publish calls = %d, want 1", len(bodies))
	}
	want := `{"kind":"recall","id":` + itoa(sent.ID) + `,"group_id":` + itoa(gid) + `,"user_id":` + itoa(alice) + `}`
	if bodies[0] != want {
		t.Fatalf("recall publish = %s, want %s", bodies[0], want)
	}
}
