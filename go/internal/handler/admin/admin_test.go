package adminhandler_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/fengling/share-server/internal/config"
	adminhandler "github.com/fengling/share-server/internal/handler/admin"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setup(t *testing.T, s3URL string) (*httpapi.Server, *store.Memory) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	clientCfg := s3.Config{}
	if s3URL != "" {
		clientCfg = s3.Config{Endpoint: s3URL, Bucket: "bucket", Region: "us-east-1",
			AccessKey: "AK", SecretKey: "SK", PublicURL: "https://cdn.test"}
	}
	adminhandler.Register(reg, st, s3.New(clientCfg))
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
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestAdminAuthMatrix(t *testing.T) {
	srv, st := setup(t, "")
	_, normal := seedUser(t, st, "user", "user")
	_, admin := seedUser(t, st, "root", "admin")

	type actionCase struct {
		name   string
		method string
	}
	actions := []actionCase{
		{"admin_groups", "GET"}, {"admin_group_save", "POST"}, {"admin_group_delete", "POST"},
		{"admin_group_members", "GET"}, {"admin_group_member_remove", "POST"},
		{"admin_social_messages", "GET"}, {"admin_social_message_delete", "POST"},
		{"admin_social_message_clear", "POST"}, {"admin_notify_send", "POST"},
		{"admin_notification_list", "GET"}, {"admin_notification_delete", "POST"},
		{"admin_pm_conversations", "GET"}, {"admin_pm_messages", "GET"},
		{"admin_pm_message_delete", "POST"}, {"admin_pm_clear", "POST"},
		{"admin_user_tags_set", "POST"}, {"admin_tags", "GET"},
		{"admin_tag_preset_save", "POST"}, {"admin_tag_preset_delete", "POST"},
	}
	for _, ac := range actions {
		var anon, norm, adm *httptest.ResponseRecorder
		if ac.method == "GET" {
			anon = get(srv, ac.name, "", nil)
			norm = get(srv, ac.name, "", bearer(normal))
			adm = get(srv, ac.name, "", bearer(admin))
		} else {
			anon = post(srv, ac.name, `{}`, nil)
			norm = post(srv, ac.name, `{}`, bearer(normal))
			adm = post(srv, ac.name, `{}`, bearer(admin))
		}
		if anon.Code != http.StatusUnauthorized || decode(t, anon).Msg != "未登录" {
			t.Fatalf("%s anon: %d %s", ac.name, anon.Code, anon.Body.String())
		}
		if norm.Code != http.StatusForbidden || decode(t, norm).Msg != "没有权限, 仅管理员可操作" {
			t.Fatalf("%s normal: %d %s", ac.name, norm.Code, norm.Body.String())
		}
		if adm.Code == http.StatusUnauthorized || adm.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected: %d %s", ac.name, adm.Code, adm.Body.String())
		}
	}
}

func TestAdminGroupsSaveAndExplicitUpdate(t *testing.T) {
	srv, st := setup(t, "")
	_, admin := seedUser(t, st, "root", "admin")
	gid := st.AddGroup(store.Group{Name: "G", Icon: "old-icon", Description: "old-desc",
		Notice: "old-notice", SortOrder: 5, IsActive: 1})
	st.AddGroupMember(gid, 1, "member", "")
	m1 := st.AddGroupMessage(store.Message{GroupID: gid, UserID: 1, Content: "one"})
	_ = st.AddGroupMessage(store.Message{GroupID: gid, UserID: 1, Content: "two", IsRecalled: 1})

	e := expectOK(t, get(srv, "admin_groups", "", bearer(admin)))
	var list struct {
		List []struct {
			ID           int64 `json:"id"`
			MemberCount  int64 `json:"member_count"`
			MessageCount int64 `json:"message_count"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.List) != 1 || list.List[0].ID != gid || list.List[0].MemberCount != 1 || list.List[0].MessageCount != 2 {
		t.Fatalf("admin groups: %s", e.Data)
	}

	// Only name is submitted: every other column must stay untouched.
	expectOK(t, post(srv, "admin_group_save", `{"id":`+itoa(gid)+`,"name":"Renamed"}`, bearer(admin)))
	after, _ := st.GetGroup(t.Context(), gid)
	if after.Name != "Renamed" || after.Icon != "old-icon" || after.Description != "old-desc" ||
		after.Notice != "old-notice" || after.SortOrder != 5 || after.IsActive != 1 {
		t.Fatalf("half-overwrite regression: %+v", after)
	}
	// Explicit empty/0 values do overwrite.
	expectOK(t, post(srv, "admin_group_save",
		`{"id":`+itoa(gid)+`,"icon":"","description":"","sort_order":0,"is_active":0,"all_muted":1,"notice":""}`,
		bearer(admin)))
	after, _ = st.GetGroup(t.Context(), gid)
	if after.Icon != "" || after.Description != "" || after.SortOrder != 0 || after.IsActive != 0 ||
		after.AllMuted != 1 || after.Notice != "" {
		t.Fatalf("explicit update: %+v", after)
	}

	// Create defaults + duplicate name.
	e = expectOK(t, post(srv, "admin_group_save", `{"name":"Second"}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	g, _ := st.GetGroup(t.Context(), created.ID)
	if created.ID == 0 || g.IsActive != 1 || g.Icon != "" || g.Description != "" || g.Notice != "" {
		t.Fatalf("create defaults: %+v", g)
	}
	expectErr(t, post(srv, "admin_group_save", `{"name":"Second"}`, bearer(admin)),
		http.StatusBadRequest, 1, "已存在同名群组")
	expectErr(t, post(srv, "admin_group_save", `{"name":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "群组名称不能为空")
	expectErr(t, post(srv, "admin_group_save", `{"name":"`+strings.Repeat("界", 21)+`"}`, bearer(admin)),
		http.StatusBadRequest, 1, "群组名称不能超过 20 个字")
	_ = m1
}

func TestGroupDeleteGuard(t *testing.T) {
	srv, st := setup(t, "")
	_, admin := seedUser(t, st, "root", "admin")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMessage(store.Message{GroupID: gid, UserID: 1, Content: "keep"})

	expectErr(t, post(srv, "admin_group_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if groups, _ := st.ListAllGroups(t.Context()); len(groups) != 1 {
		t.Fatal("id<=0 deleted a group")
	}
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 1 {
		t.Fatal("id<=0 deleted messages")
	}
	expectOK(t, post(srv, "admin_group_delete", `{"id":`+itoa(gid)+`}`, bearer(admin)))
	if groups, _ := st.ListAllGroups(t.Context()); len(groups) != 0 {
		t.Fatal("group not deleted")
	}
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 0 {
		t.Fatal("group messages not deleted")
	}
}

func TestAdminGroupMembersAndRemove(t *testing.T) {
	srv, st := setup(t, "")
	adminID, admin := seedUser(t, st, "root", "admin")
	uid, _ := seedUser(t, st, "alice", "user")
	gid := st.AddGroup(store.Group{Name: "G", IsActive: 1})
	st.AddGroupMember(gid, uid, "member", "2026-01-01 00:00:00")
	st.AddGroupMember(gid, adminID, "owner", "2025-01-01 00:00:00")

	e := expectOK(t, get(srv, "admin_group_members", "group_id="+itoa(gid), bearer(admin)))
	var d struct {
		List []struct {
			ID      int64  `json:"id"`
			Role    string `json:"role"`
			IsAdmin int64  `json:"is_admin"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || d.List[0].ID != adminID || d.List[0].Role != "owner" || d.List[0].IsAdmin != 1 {
		t.Fatalf("members: %s", e.Data)
	}
	if strings.Contains(string(e.Data), `"mute_left"`) {
		t.Fatal("admin member list must not contain mute fields")
	}
	e = expectOK(t, get(srv, "admin_group_members", "group_id="+itoa(gid)+"&keyword=ali", bearer(admin)))
	_ = json.Unmarshal(e.Data, &d)
	if d.Total != 1 || d.List[0].ID != uid {
		t.Fatalf("keyword: %s", e.Data)
	}

	expectErr(t, post(srv, "admin_group_member_remove", `{"group_id":`+itoa(gid)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if members, _, _ := st.GroupCounts(t.Context(), []int64{gid}); members[gid] != 2 {
		t.Fatal("missing user_id removed a member")
	}
	expectOK(t, post(srv, "admin_group_member_remove", `{"group_id":`+itoa(gid)+`,"user_id":`+itoa(uid)+`}`, bearer(admin)))
	if members, _, _ := st.GroupCounts(t.Context(), []int64{gid}); members[gid] != 1 {
		t.Fatal("member not removed")
	}
	expectErr(t, post(srv, "admin_group_member_remove", `{"group_id":`+itoa(gid)+`,"user_id":`+itoa(uid)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "成员不存在")
}

func TestAdminSocialMessagesAndClearGuards(t *testing.T) {
	srv, st := setup(t, "")
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	gid := st.AddGroup(store.Group{Name: "Group One", IsActive: 1})
	st.AddGroupMessage(store.Message{ID: 1, GroupID: gid, UserID: uid, Content: "hello world"})
	st.AddGroupMessage(store.Message{ID: 2, GroupID: gid, UserID: uid, Content: "delete me"})

	e := expectOK(t, get(srv, "admin_social_messages", "group_id="+itoa(gid)+"&keyword=hello", bearer(admin)))
	var d struct {
		List []struct {
			GroupName string `json:"group_name"`
			Nickname  string `json:"nickname"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 1 || len(d.List) != 1 || d.List[0].GroupName != "Group One" || d.List[0].Nickname != "alice" {
		t.Fatalf("admin messages: %s", e.Data)
	}

	expectErr(t, post(srv, "admin_social_message_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 2 {
		t.Fatal("id<=0 deleted a message")
	}
	expectOK(t, post(srv, "admin_social_message_delete", `{"id":2}`, bearer(admin)))
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 1 {
		t.Fatal("message not deleted")
	}

	expectErr(t, post(srv, "admin_social_message_clear", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 1 {
		t.Fatal("missing scope cleared messages")
	}
	e = expectOK(t, post(srv, "admin_social_message_clear", `{"group_id":`+itoa(gid)+`}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted":1`) {
		t.Fatalf("clear: %s", e.Data)
	}
	if _, total, _ := st.ListAdminMessages(t.Context(), 0, "", 0, 10); total != 0 {
		t.Fatal("clear did not delete the group messages")
	}
}

func TestAdminNotifySend(t *testing.T) {
	srv, st := setup(t, "")
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "admin_notify_send", `{"content":"x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "标题不能为空")
	expectErr(t, post(srv, "admin_notify_send", `{"title":"t"}`, bearer(admin)),
		http.StatusBadRequest, 1, "内容不能为空")
	expectErr(t, post(srv, "admin_notify_send", `{"title":"`+strings.Repeat("界", 51)+`","content":"x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "标题不能超过 50 个字")
	expectErr(t, post(srv, "admin_notify_send", `{"title":"t","content":"x","target":9999}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")

	e := expectOK(t, post(srv, "admin_notify_send", `{"title":"all","content":"body","link":"x","type":"system"}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"count":2`) {
		t.Fatalf("send all: %s", e.Data)
	}
	found := false
	for _, n := range st.NotificationRows() {
		if n.UserID == uid && n.Title == "all" && n.Type == "system" && n.Link == "x" {
			found = true
		}
	}
	if !found {
		t.Fatal("broadcast notification missing")
	}
	e = expectOK(t, post(srv, "admin_notify_send", `{"title":"one","content":"body","target":`+itoa(uid)+`,"type":"weird"}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"count":1`) {
		t.Fatalf("send one: %s", e.Data)
	}
	for _, n := range st.NotificationRows() {
		if n.UserID == uid && n.Title == "one" && n.Type != "admin" {
			t.Fatalf("type normalization: %+v", n)
		}
	}
}

func TestAdminNotificationDeleteGuards(t *testing.T) {
	srv, st := setup(t, "")
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	_ = st.PushNotification(t.Context(), uid, "keep", "body", "system")
	_ = st.PushNotification(t.Context(), uid, "delete", "body", "system")

	expectErr(t, post(srv, "admin_notification_delete", `{"id":0}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if len(st.NotificationRows()) != 2 {
		t.Fatal("id<=0 cleared notifications")
	}
	e := expectOK(t, get(srv, "admin_notification_list", "", bearer(admin)))
	var d struct {
		List []struct {
			UserName string  `json:"user_name"`
			Nickname *string `json:"nickname"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 2 || d.List[0].UserName != "alice" || d.List[0].Nickname == nil {
		t.Fatalf("admin notification list: %s", e.Data)
	}

	n := st.NotificationRows()[1]
	expectOK(t, post(srv, "admin_notification_delete", `{"id":`+itoa(n.ID)+`}`, bearer(admin)))
	if len(st.NotificationRows()) != 1 {
		t.Fatal("single delete failed")
	}
	e = expectOK(t, post(srv, "admin_notification_delete", `{"all":1}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"cleared":true`) {
		t.Fatalf("clear all: %s", e.Data)
	}
	if len(st.NotificationRows()) != 0 {
		t.Fatal("all=1 did not clear")
	}
}

func TestAdminPMListDeleteAndClearGuards(t *testing.T) {
	srv, st := setup(t, "")
	a, _ := seedUser(t, st, "alice", "user")
	b, _ := seedUser(t, st, "bob", "user")
	_, admin := seedUser(t, st, "root", "admin")
	st.AddConversation(a, b, 7)
	st.AddPMMessage(store.PMMessage{ID: 1, ConvID: 7, FromUser: a, ToUser: b, Content: "hello"})
	st.AddPMMessage(store.PMMessage{ID: 2, ConvID: 7, FromUser: b, ToUser: a, Content: "world"})

	e := expectOK(t, get(srv, "admin_pm_conversations", "", bearer(admin)))
	var convs struct {
		List []struct {
			ID           int64 `json:"id"`
			MessageCount int64 `json:"message_count"`
			UserA        struct {
				Nickname string `json:"nickname"`
			} `json:"user_a"`
			LastContent string `json:"last_content"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &convs); err != nil {
		t.Fatal(err)
	}
	if convs.Total != 1 || convs.List[0].ID != 7 || convs.List[0].MessageCount != 2 || convs.List[0].LastContent != "world" {
		t.Fatalf("admin conversations: %s", e.Data)
	}

	expectErr(t, get(srv, "admin_pm_messages", "", bearer(admin)), http.StatusBadRequest, 1, "参数错误")
	expectErr(t, get(srv, "admin_pm_messages", "conv_id=999", bearer(admin)), http.StatusBadRequest, 1, "会话不存在")
	e = expectOK(t, get(srv, "admin_pm_messages", "conv_id=7", bearer(admin)))
	var msgs struct {
		List []struct {
			FromName string `json:"from_name"`
			ToName   string `json:"to_name"`
			Content  string `json:"content"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &msgs); err != nil {
		t.Fatal(err)
	}
	if msgs.Total != 2 || msgs.List[0].FromName != "bob" || msgs.List[0].ToName != "alice" {
		t.Fatalf("admin pm messages: %s", e.Data)
	}

	expectErr(t, post(srv, "admin_pm_message_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if _, total, _ := st.AdminPMMessages(t.Context(), 7, "", 0, 10); total != 2 {
		t.Fatal("id<=0 deleted a pm message")
	}
	expectOK(t, post(srv, "admin_pm_message_delete", `{"id":2}`, bearer(admin)))
	conv, _ := st.GetConversation(t.Context(), 7)
	if conv.LastMessageID != 1 {
		t.Fatalf("conversation last not recomputed: %+v", conv)
	}

	expectErr(t, post(srv, "admin_pm_clear", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "请选择会话")
	if _, total, _ := st.AdminPMMessages(t.Context(), 7, "", 0, 10); total != 1 {
		t.Fatal("conv_id missing cleared a conversation")
	}
	e = expectOK(t, post(srv, "admin_pm_clear", `{"conv_id":7}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted":1`) {
		t.Fatalf("pm clear: %s", e.Data)
	}
	if _, total, _ := st.AdminPMMessages(t.Context(), 7, "", 0, 10); total != 0 {
		t.Fatal("pm clear did not delete messages")
	}
}

func TestAdminTags(t *testing.T) {
	srv, st := setup(t, "")
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	st.SetSetting("user_tag_presets", `["官方","已核实"]`)

	expectErr(t, post(srv, "admin_user_tags_set", `{"user_id":0,"tags":"x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "admin_user_tags_set", `{"user_id":999,"tags":"x"}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")
	e := expectOK(t, post(srv, "admin_user_tags_set",
		`{"user_id":`+itoa(uid)+`,"tags":"a，b、a，123456789012，c，d，e，f"}`, bearer(admin)))
	var d struct {
		Tags []string `json:"tags"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Tags) != 5 || d.Tags[0] != "a" || d.Tags[4] != "e" {
		t.Fatalf("normalized tags: %s", e.Data)
	}
	u, _ := st.FindUserByID(t.Context(), uid)
	if u.Tags != "a,b,c,d,e" {
		t.Fatalf("stored tags: %q", u.Tags)
	}

	e = expectOK(t, get(srv, "admin_tags", "", bearer(admin)))
	var tags struct {
		Presets []string `json:"presets"`
		Used    []string `json:"used"`
	}
	if err := json.Unmarshal(e.Data, &tags); err != nil {
		t.Fatal(err)
	}
	if len(tags.Presets) != 2 || len(tags.Used) != 5 {
		t.Fatalf("admin tags: %s", e.Data)
	}

	e = expectOK(t, post(srv, "admin_tag_preset_save", `{"tag":"新标签"}`, bearer(admin)))
	_ = json.Unmarshal(e.Data, &tags)
	if len(tags.Presets) != 3 {
		t.Fatalf("preset save: %s", e.Data)
	}
	expectErr(t, post(srv, "admin_tag_preset_save", `{"tag":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "标签不能为空")
	expectErr(t, post(srv, "admin_tag_preset_save", `{"tag":"`+strings.Repeat("界", 11)+`"}`, bearer(admin)),
		http.StatusBadRequest, 1, "标签不能超过 10 个字")
	e = expectOK(t, post(srv, "admin_tag_preset_delete", `{"tag":"新标签"}`, bearer(admin)))
	_ = json.Unmarshal(e.Data, &tags)
	if len(tags.Presets) != 2 {
		t.Fatalf("preset delete: %s", e.Data)
	}

	// 30 preset cap.
	presets := make([]string, 30)
	for i := range presets {
		presets[i] = "p" + itoa(int64(i))
	}
	st.SetSetting("user_tag_presets", marshal(presets))
	expectErr(t, post(srv, "admin_tag_preset_save", `{"tag":"overflow"}`, bearer(admin)),
		http.StatusBadRequest, 1, "预设标签最多 30 个")
}

func marshal(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// --- group icon upload (fake S3) ---

type s3Capture struct {
	mu    sync.Mutex
	paths []string
	body  []byte
}

func (s *s3Capture) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.paths = append(s.paths, r.URL.Path)
	s.body = body
	s.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

func TestAdminGroupSaveIconFile(t *testing.T) {
	cap := &s3Capture{}
	fs := httptest.NewServer(http.HandlerFunc(cap.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, admin := seedUser(t, st, "root", "admin")

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("name", "With Icon")
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="icon_file"; filename="icon.png"`)
	h.Set("Content-Type", "image/png")
	part, _ := mw.CreatePart(h)
	_, _ = part.Write(pngBytes(t, 300, 200))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api.php?action=admin_group_save", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+admin)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	e := expectOK(t, rec)
	var d struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	g, _ := st.GetGroup(t.Context(), d.ID)
	if !strings.HasPrefix(g.Icon, "https://cdn.test/group_icons/") {
		t.Fatalf("icon url: %q", g.Icon)
	}
	cap.mu.Lock()
	defer cap.mu.Unlock()
	if len(cap.paths) != 1 || !strings.HasPrefix(cap.paths[0], "/bucket/group_icons/") {
		t.Fatalf("s3 paths: %v", cap.paths)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 240, G: 30, B: 40, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
