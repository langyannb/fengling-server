package socialhandler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	socialhandler "github.com/fengling/share-server/internal/handler/social"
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
	socialhandler.Register(reg, st, n, "")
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

func TestSocialRegistry(t *testing.T) {
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	socialhandler.Register(reg, st, nil, "")
	impl, total := reg.Stats()
	if total != 140 || impl != 15 {
		t.Fatalf("impl/total = %d/%d, want 15/140", impl, total)
	}
}

func TestSocialGroupsVisibilityAndAggregates(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, aliceToken := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")

	g2 := st.AddGroup(store.Group{Name: "Second", SortOrder: 1, IsActive: 1})
	g1 := st.AddGroup(store.Group{Name: "First", SortOrder: 2, IsActive: 1})
	st.AddGroup(store.Group{Name: "Hidden", IsActive: 0})
	st.AddGroupMember(g1, alice, "member", "2026-01-01 00:00:00")
	st.AddGroupMember(g1, bob, "member", "2026-01-02 00:00:00")
	st.AddGroupMember(g2, alice, "owner", "2026-01-01 00:00:00")
	st.AddGroupMute(g2, alice)

	st.AddGroupMessage(store.Message{ID: 1, GroupID: g1, UserID: alice, Content: "hello"})
	st.AddGroupMessage(store.Message{ID: 2, GroupID: g1, UserID: bob, Content: "at", AtUsers: "0," + itoa(alice)})
	st.AddGroupMessage(store.Message{ID: 3, GroupID: g1, UserID: bob, Content: "recalled", IsRecalled: 1})
	st.AddGroupMessage(store.Message{ID: 4, GroupID: g2, UserID: alice, Content: "second"})

	e := expectOK(t, get(srv, "social_groups", "", nil))
	var guest struct {
		List []struct {
			ID           int64 `json:"id"`
			MemberCount  int64 `json:"member_count"`
			MessageCount int64 `json:"message_count"`
			IsMember     int64 `json:"is_member"`
			LastMessage  *struct {
				Content string `json:"content"`
			} `json:"last_message"`
			Unread int64 `json:"unread"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &guest); err != nil {
		t.Fatal(err)
	}
	if len(guest.List) != 2 || guest.List[0].ID != g2 || guest.List[1].ID != g1 {
		t.Fatalf("group order/hidden: %s", e.Data)
	}
	if guest.List[1].MemberCount != 2 || guest.List[1].MessageCount != 2 {
		t.Fatalf("guest counts: %s", e.Data)
	}
	if guest.List[0].IsMember != 0 || guest.List[1].IsMember != 0 || guest.List[0].Unread != 0 {
		t.Fatalf("guest relation fields: %s", e.Data)
	}
	if guest.List[1].LastMessage == nil || guest.List[1].LastMessage.Content != "at" {
		t.Fatalf("last message should skip recalled: %s", e.Data)
	}

	e = expectOK(t, get(srv, "social_groups", "", bearer(aliceToken)))
	var mineWrap struct {
		List []struct {
			ID          int64 `json:"id"`
			IsMember    int64 `json:"is_member"`
			Muted       int64 `json:"muted"`
			Unread      int64 `json:"unread"`
			FirstUnread int64 `json:"first_unread_id"`
			AtMe        int64 `json:"at_me"`
			AtAll       int64 `json:"at_all"`
			AtMeFirst   int64 `json:"at_me_first"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &mineWrap); err != nil {
		t.Fatal(err)
	}
	mine := mineWrap.List
	if mine[0].IsMember != 1 || mine[0].Muted != 1 {
		t.Fatalf("own membership/mute: %s", e.Data)
	}
	if mine[1].Unread != 1 || mine[1].FirstUnread != 2 || mine[1].AtMe != 1 || mine[1].AtAll != 1 || mine[1].AtMeFirst != 2 {
		t.Fatalf("unread/mentions: %s", e.Data)
	}
}

func TestSocialGroupDetail(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, _ := seedUser(t, st, "alice", "user", "Alice")
	admin, _ := seedUser(t, st, "root", "admin", "Root")
	gid := st.AddGroup(store.Group{Name: "G", Notice: "hello", IsActive: 1})
	st.AddGroupMember(gid, alice, "member", "")
	st.AddGroupMessage(store.Message{ID: 1, GroupID: gid, UserID: alice, Content: "a"})
	st.AddGroupMessage(store.Message{ID: 2, GroupID: gid, UserID: admin, Content: "b"})

	e := expectOK(t, get(srv, "social_group", "id="+itoa(gid), nil))
	var d struct {
		Group struct {
			ID           int64 `json:"id"`
			MemberCount  int64 `json:"member_count"`
			MessageCount int64 `json:"message_count"`
			IsMember     int64 `json:"is_member"`
		} `json:"group"`
		Notice string `json:"notice"`
		Admins []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"admins"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Group.ID != gid || d.Notice != "hello" || d.Group.MemberCount != 1 || d.Group.MessageCount != 2 {
		t.Fatalf("detail: %s", e.Data)
	}
	if len(d.Admins) != 1 || d.Admins[0].Username != "root" {
		t.Fatalf("admins: %s", e.Data)
	}

	inactive := st.AddGroup(store.Group{Name: "Off", IsActive: 0})
	expectErr(t, get(srv, "social_group", "id="+itoa(inactive), nil), http.StatusBadRequest, 1, "群组不存在或已停用")
	expectErr(t, get(srv, "social_group", "id=9999", nil), http.StatusBadRequest, 1, "群组不存在或已停用")
}

func TestSocialMessagesPaginationAndQuote(t *testing.T) {
	srv, st := setup(t, "", "")
	alice, token := seedUser(t, st, "alice", "user", "Alice")
	bob, _ := seedUser(t, st, "bob", "user", "Bob")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	for i := int64(1); i <= 10; i++ {
		uid := alice
		if i%2 == 0 {
			uid = bob
		}
		st.AddGroupMessage(store.Message{ID: i, GroupID: gid, UserID: uid, Content: "m" + itoa(i), CreatedAt: "2026-01-01 10:00:00"})
	}
	_ = bob

	expectErr(t, get(srv, "social_messages", "group_id="+itoa(gid), nil), http.StatusUnauthorized, 401, "登录已失效")

	e := expectOK(t, get(srv, "social_messages", "group_id="+itoa(gid)+"&limit=4", bearer(token)))
	var page struct {
		List []struct {
			ID int64 `json:"id"`
		} `json:"list"`
		HasMore       bool  `json:"has_more"`
		HasMoreBefore bool  `json:"has_more_before"`
		Unread        int64 `json:"unread"`
		FirstUnread   int64 `json:"first_unread_id"`
		MyID          int64 `json:"my_id"`
	}
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 4 || page.List[0].ID != 7 || page.List[3].ID != 10 {
		t.Fatalf("latest page: %s", e.Data)
	}
	if !page.HasMore || !page.HasMoreBefore || page.Unread != 5 || page.FirstUnread != 2 || page.MyID != alice {
		t.Fatalf("pagination flags: %s", e.Data)
	}

	e = expectOK(t, get(srv, "social_messages", "group_id="+itoa(gid)+"&before_id=6&limit=3", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 3 || page.List[0].ID != 3 || page.List[2].ID != 5 {
		t.Fatalf("before page: %s", e.Data)
	}
	e = expectOK(t, get(srv, "social_messages", "group_id="+itoa(gid)+"&after_id=6&limit=2", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 2 || page.List[0].ID != 7 || page.List[1].ID != 8 {
		t.Fatalf("after page: %s", e.Data)
	}
	e = expectOK(t, get(srv, "social_messages", "group_id="+itoa(gid)+"&around_id=5&limit=10", bearer(token)))
	if err := json.Unmarshal(e.Data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.List) != 10 || page.List[0].ID != 1 || page.List[9].ID != 10 {
		t.Fatalf("around page: %s", e.Data)
	}

	// quote: message 2 quotes message 1.
	st.AddGroupMessage(store.Message{ID: 11, GroupID: gid, UserID: bob, Content: "reply", QuoteID: 1})
	e = expectOK(t, get(srv, "social_messages", "group_id="+itoa(gid)+"&after_id=10", bearer(token)))
	var quoted struct {
		List []struct {
			QuoteID       int64  `json:"quote_id"`
			QuoteNickname string `json:"quote_nickname"`
			QuoteContent  string `json:"quote_content"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &quoted); err != nil {
		t.Fatal(err)
	}
	if len(quoted.List) != 1 || quoted.List[0].QuoteID != 1 ||
		quoted.List[0].QuoteNickname != "Alice" || quoted.List[0].QuoteContent != "m1" {
		t.Fatalf("quote: %s", e.Data)
	}

	inactive := st.AddGroup(store.Group{Name: "Off", IsActive: 0})
	expectErr(t, get(srv, "social_messages", "group_id="+itoa(inactive), bearer(token)),
		http.StatusBadRequest, 1, "群组不存在或已停用")
}

func TestSocialGroupMembersAndImages(t *testing.T) {
	srv, st := setup(t, "", "")
	owner, _ := seedUser(t, st, "owner", "user", "Owner")
	member, memberToken := seedUser(t, st, "member", "user", "Member")
	blank, _ := seedUser(t, st, "blank", "user", "")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, member, "member", "2026-01-02 00:00:00")
	st.AddGroupMember(gid, owner, "owner", "2026-01-01 00:00:00")
	st.AddGroupMember(gid, blank, "member", "2026-01-03 00:00:00")
	past := "2099-01-01 00:00:00"
	st.AddUserMute(blank, gid, &past, "spam")

	// images: one from blank without nickname, one recalled, one text-only.
	st.AddGroupMessage(store.Message{ID: 1, GroupID: gid, UserID: owner, Content: "x", Image: "https://img/1", ImageW: 10, ImageH: 20})
	st.AddGroupMessage(store.Message{ID: 2, GroupID: gid, UserID: blank, Image: "https://img/2"})
	st.AddGroupMessage(store.Message{ID: 3, GroupID: gid, UserID: owner, Image: "https://img/3", IsRecalled: 1})
	st.AddGroupMessage(store.Message{ID: 4, GroupID: gid, UserID: owner, Content: "no image"})

	e := expectOK(t, get(srv, "social_group_members", "group_id="+itoa(gid), nil))
	var guest struct {
		List []struct {
			ID         int64  `json:"id"`
			Role       string `json:"role"`
			Nickname   string `json:"nickname"`
			Muted      int64  `json:"muted"`
			MuteReason string `json:"mute_reason"`
		} `json:"list"`
		Total       int   `json:"total"`
		IsMember    int64 `json:"is_member"`
		MemberCount int64 `json:"member_count"`
	}
	if err := json.Unmarshal(e.Data, &guest); err != nil {
		t.Fatal(err)
	}
	if guest.Total != 3 || guest.MemberCount != 3 || guest.IsMember != 0 {
		t.Fatalf("member counts: %s", e.Data)
	}
	if guest.List[0].Role != "owner" || guest.List[0].ID != owner {
		t.Fatalf("owner should sort first: %s", e.Data)
	}
	if guest.List[2].Muted != 1 || guest.List[2].MuteReason != "spam" || guest.List[2].Nickname != "blank" {
		t.Fatalf("member mute/nickname: %s", e.Data)
	}

	e = expectOK(t, get(srv, "social_group_members", "group_id="+itoa(gid)+"&keyword=own", bearer(memberToken)))
	if err := json.Unmarshal(e.Data, &guest); err != nil {
		t.Fatal(err)
	}
	if guest.Total != 1 || guest.List[0].ID != owner || guest.IsMember != 1 {
		t.Fatalf("keyword/is_member: %s", e.Data)
	}

	e = expectOK(t, get(srv, "social_group_images", "group_id="+itoa(gid), nil))
	var gallery struct {
		List []struct {
			ID       int64  `json:"id"`
			Nickname string `json:"nickname"`
		} `json:"list"`
		Total   int  `json:"total"`
		HasMore bool `json:"has_more"`
	}
	if err := json.Unmarshal(e.Data, &gallery); err != nil {
		t.Fatal(err)
	}
	if gallery.Total != 2 || len(gallery.List) != 2 || gallery.List[0].ID != 2 || gallery.HasMore {
		t.Fatalf("gallery: %s", e.Data)
	}
	if gallery.List[0].Nickname != "用户"+itoa(blank) {
		t.Fatalf("image nickname fallback: %s", e.Data)
	}
	e = expectOK(t, get(srv, "social_group_images", "group_id="+itoa(gid)+"&page=1&page_size=1", nil))
	if err := json.Unmarshal(e.Data, &gallery); err != nil {
		t.Fatal(err)
	}
	if len(gallery.List) != 1 || !gallery.HasMore {
		t.Fatalf("gallery paging: %s", e.Data)
	}

	expectErr(t, get(srv, "social_group_members", "group_id=0", nil), http.StatusBadRequest, 1, "参数错误")
	expectErr(t, get(srv, "social_group_images", "group_id=0", nil), http.StatusBadRequest, 1, "参数错误")
}
