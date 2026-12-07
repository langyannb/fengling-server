package accounthandler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/fengling/share-server/internal/auth"
	"github.com/fengling/share-server/internal/config"
	accounthandler "github.com/fengling/share-server/internal/handler/account"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type fakeSender struct {
	to, code, purpose string
	err               error
	calls             int
}

func (f *fakeSender) SendCode(to, code, purpose string) error {
	f.calls++
	f.to, f.code, f.purpose = to, code, purpose
	return f.err
}

func setup(t *testing.T) (*httpapi.Server, *store.Memory, *fakeSender) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	sender := &fakeSender{}
	reg := httpapi.NewRegistry()
	accounthandler.Register(reg, st, sender)
	return httpapi.New(cfg, st, reg, nil), st, sender
}

func seedUser(t *testing.T, st *store.Memory, username, role, password, email, avatar string) (int64, string) {
	return seedUserTags(t, st, username, role, password, email, avatar, "")
}

func seedUserTags(t *testing.T, st *store.Memory, username, role, password, email, avatar, tags string) (int64, string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: string(hash), Nickname: username,
		Email: email, EmailVerified: 1, Avatar: avatar, Role: role, IsActive: 1, Tags: tags,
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

func ptr(v string) *string { return &v }

func TestAccountRegistry(t *testing.T) {
	_, _, _ = setup(t)
	reg := httpapi.NewRegistry()
	st := store.NewMemory()
	accounthandler.Register(reg, st, &fakeSender{})
	impl, total := reg.Stats()
	if total != 140 || impl != 5 {
		t.Fatalf("impl/total = %d/%d, want 5/140", impl, total)
	}
	for _, name := range []string{"user_update", "user_password", "user_profile", "email_verify_send", "email_verify"} {
		if a := reg.Get(name); a == nil || !a.Implemented {
			t.Fatalf("%s not implemented", name)
		}
	}
}

func TestUserUpdateValidationAndClear(t *testing.T) {
	srv, st, _ := setup(t)
	id, token := seedUser(t, st, "alice", "user", "oldpass1", "a@example.com", "https://img/a.png")

	expectErr(t, post(srv, "user_update", `{}`, nil), http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "user_update", `{}`, bearer(token)), http.StatusBadRequest, 1, "没有需要更新的内容")
	expectErr(t, post(srv, "user_update", `{"nickname":"   "}`, bearer(token)), http.StatusBadRequest, 1, "昵称不能为空")
	expectErr(t, post(srv, "user_update", `{"nickname":"`+strings.Repeat("界", 21)+`"}`, bearer(token)),
		http.StatusBadRequest, 1, "昵称不能超过 20 个字")
	expectErr(t, post(srv, "user_update", `{"bio":"`+strings.Repeat("a", 101)+`"}`, bearer(token)),
		http.StatusBadRequest, 1, "简介不能超过 100 个字")
	expectErr(t, post(srv, "user_update", `{"avatar":"ftp://x"}`, bearer(token)),
		http.StatusBadRequest, 1, "头像地址不合法")

	e := expectOK(t, post(srv, "user_update", `{"nickname":"  新昵称  ","bio":"","avatar":""}`, bearer(token)))
	var u struct {
		Nickname string   `json:"nickname"`
		Bio      string   `json:"bio"`
		Avatar   string   `json:"avatar"`
		Tags     []string `json:"tags"`
	}
	if err := json.Unmarshal(e.Data, &u); err != nil {
		t.Fatal(err)
	}
	if u.Nickname != "新昵称" || u.Bio != "" || u.Avatar != "" {
		t.Fatalf("user_update clear/trim wrong: %s", e.Data)
	}
	saved, _ := st.FindUserByID(t.Context(), id)
	if saved.Nickname != "新昵称" || saved.Bio != "" || saved.Avatar != "" {
		t.Fatalf("store not updated: %+v", saved)
	}
}

func TestUserPasswordKeepsTokenValid(t *testing.T) {
	srv, st, _ := setup(t)
	id, token := seedUser(t, st, "bob", "user", "oldpass1", "b@example.com", "")

	expectErr(t, post(srv, "user_password", `{"old_password":"oldpass1","new_password":"newpass1"}`, nil),
		http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "user_password", `{"old_password":"oldpass1","new_password":"12345"}`, bearer(token)),
		http.StatusBadRequest, 1, "密码至少 6 位")
	expectErr(t, post(srv, "user_password", `{"old_password":"wrong","new_password":"newpass1"}`, bearer(token)),
		http.StatusBadRequest, 1, "原密码不正确")

	expectOK(t, post(srv, "user_password", `{"old_password":"oldpass1","new_password":"newpass1"}`, bearer(token)))

	u, _ := st.FindUserByID(t.Context(), id)
	if auth.CheckPassword(u.PasswordHash, "oldpass1") {
		t.Fatal("old password still matches")
	}
	if !auth.CheckPassword(u.PasswordHash, "newpass1") {
		t.Fatal("new password does not match")
	}
	// PHP only updates users.password, so the existing token must keep working.
	if _, err := st.FindUserByToken(t.Context(), token); err != nil {
		t.Fatalf("old token was invalidated: %v", err)
	}
	e := expectOK(t, get(srv, "user_profile", "user_id="+itoa(id), bearer(token)))
	if !bytes.Contains(e.Data, []byte(`"is_me":1`)) {
		t.Fatalf("old token no longer authenticated: %s", e.Data)
	}
}

func TestUserProfileRelationsAndMutes(t *testing.T) {
	srv, st, _ := setup(t)
	target, _ := seedUserTags(t, st, "target", "user", "pw123456", "t@example.com", "", "a, b, a, 123456789012, c, d, e, f")
	me, meToken := seedUser(t, st, "me", "user", "pw123456", "m@example.com", "")
	_, adminToken := seedUser(t, st, "root", "admin", "pw123456", "r@example.com", "")
	adminTarget, _ := seedUser(t, st, "boss", "admin", "pw123456", "b@example.com", "")

	// Empty nickname must fall back to username in the response.
	if err := st.UpdateUserProfile(t.Context(), target, ptr(""), ptr("bio"), ptr("")); err != nil {
		t.Fatal(err)
	}

	st.AddSocialMessage(target, 10, false)
	st.AddSocialMessage(target, 11, false)
	st.AddSocialMessage(target, 13, true) // recalled: not counted
	st.AddSocialMessage(me, 10, false)
	st.AddSocialMessage(me, 12, false)
	st.AddConversation(me, target, 42)

	future := time.Now().Add(72 * time.Hour).Format("2006-01-02 15:04:05")
	st.AddUserMute(target, 0, nil, "全站原因")
	st.AddUserMute(target, 5, &future, "本群原因")

	e := expectOK(t, get(srv, "user_profile", "user_id="+itoa(target), nil))
	var anon struct {
		ID             int64    `json:"id"`
		Nickname       string   `json:"nickname"`
		MessageCount   int      `json:"message_count"`
		SameGroups     int      `json:"same_groups"`
		IsMe           int      `json:"is_me"`
		CanChat        int      `json:"can_chat"`
		ConvID         int64    `json:"conv_id"`
		Tags           []string `json:"tags"`
		Muted          int      `json:"muted"`
		MuteLeft       string   `json:"mute_left"`
		MuteReason     string   `json:"mute_reason"`
		GlobalMuted    int      `json:"global_muted"`
		GlobalMuteLeft string   `json:"global_mute_left"`
		IsAdminMe      int      `json:"is_admin_me"`
		CanMute        int      `json:"can_mute"`
	}
	if err := json.Unmarshal(e.Data, &anon); err != nil {
		t.Fatal(err)
	}
	if anon.Nickname != "target" || anon.MessageCount != 2 || anon.SameGroups != 0 || anon.IsMe != 0 ||
		anon.CanChat != 0 || anon.ConvID != 0 || anon.GlobalMuted != 1 || anon.GlobalMuteLeft != "永久" ||
		anon.IsAdminMe != 0 || anon.CanMute != 0 {
		t.Fatalf("anonymous profile: %s", e.Data)
	}
	if len(anon.Tags) != 5 || anon.Tags[0] != "a" || anon.Tags[4] != "e" {
		t.Fatalf("tags normalization: %s", e.Data)
	}

	e = expectOK(t, get(srv, "user_profile", "user_id="+itoa(target)+"&group_id=5", bearer(meToken)))
	var mine struct {
		SameGroups  int    `json:"same_groups"`
		IsMe        int    `json:"is_me"`
		CanChat     int    `json:"can_chat"`
		ConvID      int64  `json:"conv_id"`
		GroupID     int64  `json:"group_id"`
		Muted       int    `json:"muted"`
		MuteLeft    string `json:"mute_left"`
		MuteReason  string `json:"mute_reason"`
		GlobalMuted int    `json:"global_muted"`
		CanMute     int    `json:"can_mute"`
	}
	if err := json.Unmarshal(e.Data, &mine); err != nil {
		t.Fatal(err)
	}
	if mine.SameGroups != 1 || mine.CanChat != 1 || mine.ConvID != 42 || mine.IsMe != 0 {
		t.Fatalf("logged-in relations: %s", e.Data)
	}
	if mine.GroupID != 5 || mine.Muted != 1 || mine.MuteReason != "本群原因" || mine.MuteLeft == "" {
		t.Fatalf("group mute: %s", e.Data)
	}
	if mine.GlobalMuted != 1 {
		t.Fatalf("global mute should stay visible: %s", e.Data)
	}

	e = expectOK(t, get(srv, "user_profile", "user_id="+itoa(target), bearer(meToken)))
	if !bytes.Contains(e.Data, []byte(`"is_me":0`)) || !bytes.Contains(e.Data, []byte(`"conv_id":42`)) {
		t.Fatalf("conv/is_me: %s", e.Data)
	}
	e = expectOK(t, get(srv, "user_profile", "user_id="+itoa(me), bearer(meToken)))
	if !bytes.Contains(e.Data, []byte(`"is_me":1`)) || !bytes.Contains(e.Data, []byte(`"can_chat":0`)) {
		t.Fatalf("self profile: %s", e.Data)
	}

	e = expectOK(t, get(srv, "user_profile", "user_id="+itoa(target), bearer(adminToken)))
	if !bytes.Contains(e.Data, []byte(`"is_admin_me":1`)) || !bytes.Contains(e.Data, []byte(`"can_mute":1`)) {
		t.Fatalf("admin viewer: %s", e.Data)
	}
	e = expectOK(t, get(srv, "user_profile", "user_id="+itoa(adminTarget), bearer(adminToken)))
	if !bytes.Contains(e.Data, []byte(`"can_mute":0`)) {
		t.Fatalf("admin cannot mute admin: %s", e.Data)
	}

	expectErr(t, get(srv, "user_profile", "user_id=0", nil), http.StatusBadRequest, 1, "参数错误")
	expectErr(t, get(srv, "user_profile", "user_id=9999", nil), http.StatusBadRequest, 1, "用户不存在")

	inactive, err := st.CreateUser(t.Context(), store.NewUser{
		Username: "gone", PasswordHash: "x", Role: "user", IsActive: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	expectErr(t, get(srv, "user_profile", "user_id="+itoa(inactive), nil), http.StatusBadRequest, 1, "用户不存在")
}

func TestUserProfileExpiredMuteIsDropped(t *testing.T) {
	srv, st, _ := setup(t)
	target, _ := seedUser(t, st, "muted", "user", "pw123456", "m@example.com", "")
	past := "2000-01-01 00:00:00"
	st.AddUserMute(target, 0, &past, "old")

	e := expectOK(t, get(srv, "user_profile", "user_id="+itoa(target), nil))
	if !bytes.Contains(e.Data, []byte(`"muted":0`)) {
		t.Fatalf("expired mute still active: %s", e.Data)
	}
}

func TestEmailVerifySend(t *testing.T) {
	srv, st, sender := setup(t)
	id, token := seedUser(t, st, "carol", "user", "pw123456", "carol@example.com", "")
	_ = id

	expectErr(t, post(srv, "email_verify_send", `{}`, nil), http.StatusUnauthorized, 401, "登录已失效")

	// Missing/wrong captcha fails first and burns the token.
	if err := st.InsertCaptcha(t.Context(), "cap1", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap1","captcha_code":"WRONG"}`, bearer(token)),
		http.StatusBadRequest, 1, "图形验证码错误或已过期")
	// The captcha is one-time, so the right code now fails too.
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap1","captcha_code":"ABCD"}`, bearer(token)),
		http.StatusBadRequest, 1, "图形验证码错误或已过期")

	if err := st.InsertCaptcha(t.Context(), "cap2", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap2","captcha_code":"ABCD","email":"bad"}`, bearer(token)),
		http.StatusBadRequest, 1, "邮箱格式不正确")

	_, _ = seedUser(t, st, "dave", "user", "pw123456", "taken@example.com", "")
	if err := st.InsertCaptcha(t.Context(), "cap3", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap3","captcha_code":"ABCD","email":"taken@example.com"}`, bearer(token)),
		http.StatusBadRequest, 1, "该邮箱已被其他账号使用")

	if err := st.InsertCaptcha(t.Context(), "cap4", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	e := expectOK(t, post(srv, "email_verify_send", `{"captcha_token":"cap4","captcha_code":"ABCD"}`, bearer(token)))
	var sent struct {
		OK        bool   `json:"ok"`
		Email     string `json:"email"`
		ExpiresIn int    `json:"expires_in"`
	}
	if err := json.Unmarshal(e.Data, &sent); err != nil {
		t.Fatal(err)
	}
	if !sent.OK || sent.Email != "carol@example.com" || sent.ExpiresIn != 300 {
		t.Fatalf("send response: %s", e.Data)
	}
	if sender.calls != 1 || sender.to != "carol@example.com" || sender.purpose != "verify" || len(sender.code) != 6 {
		t.Fatalf("sender calls: %+v", sender)
	}

	// 60s per-email throttle.
	if err := st.InsertCaptcha(t.Context(), "cap5", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap5","captcha_code":"ABCD"}`, bearer(token)),
		http.StatusBadRequest, 1, "发送太频繁, 请 60 秒后再试")

	// Hourly per-IP cap. httptest's RemoteAddr host is 192.0.2.1.
	for i := 0; i < 20; i++ {
		if err := st.InsertEmailCode(t.Context(), store.EmailCode{
			Email: "bulk@example.com", Code: "000000", Purpose: "verify", IP: "192.0.2.1",
			ExpiresAt: time.Now().Add(5 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.InsertCaptcha(t.Context(), "cap6", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"cap6","captcha_code":"ABCD","email":"new@example.com"}`, bearer(token)),
		http.StatusBadRequest, 1, "操作过于频繁, 请稍后再试")
}

func TestEmailVerifySendMailerFailure(t *testing.T) {
	srv, st, sender := setup(t)
	_, token := seedUser(t, st, "erin", "user", "pw123456", "erin@example.com", "")
	sender.err = errSendFailed
	if err := st.InsertCaptcha(t.Context(), "capx", "ABCD", "", time.Now().Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "email_verify_send", `{"captcha_token":"capx","captcha_code":"ABCD"}`, bearer(token)),
		http.StatusBadRequest, 1, "邮件发送失败, 请稍后重试")
}

func TestEmailVerify(t *testing.T) {
	srv, st, _ := setup(t)
	uid, token := seedUser(t, st, "frank", "user", "pw123456", "old@example.com", "")
	_, _ = seedUser(t, st, "grace", "user", "pw123456", "used@example.com", "")
	ctx := t.Context()

	expectErr(t, post(srv, "email_verify", `{}`, nil), http.StatusUnauthorized, 401, "登录已失效")
	expectErr(t, post(srv, "email_verify", `{"email":"bad","code":"123456"}`, bearer(token)),
		http.StatusBadRequest, 1, "邮箱格式不正确")
	expectErr(t, post(srv, "email_verify", `{"email":"new@example.com"}`, bearer(token)),
		http.StatusBadRequest, 1, "请输入验证码")
	expectErr(t, post(srv, "email_verify", `{"email":"new@example.com","code":"123456"}`, bearer(token)),
		http.StatusBadRequest, 1, "验证码错误或已过期")

	insertCode := func(email, code string, tries int) {
		if err := st.InsertEmailCode(ctx, store.EmailCode{
			Email: email, Code: code, Purpose: "verify", IP: "127.0.0.1", Tries: tries,
			ExpiresAt: time.Now().Add(5 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	insertCode("new@example.com", "111111", 0)
	expectErr(t, post(srv, "email_verify", `{"email":"new@example.com","code":"222222"}`, bearer(token)),
		http.StatusBadRequest, 1, "验证码错误或已过期")
	active, _ := st.ActiveEmailCode(ctx, "new@example.com", "verify")
	if active.Tries != 1 {
		t.Fatalf("wrong code did not increment tries: %d", active.Tries)
	}
	expectOK(t, post(srv, "email_verify", `{"email":"new@example.com","code":"111111"}`, bearer(token)))

	u, _ := st.FindUserByID(ctx, uid)
	if u.Email != "new@example.com" || u.EmailVerified != 1 {
		t.Fatalf("email not bound: %+v", u)
	}
	if st.Notifications() != 1 {
		t.Fatalf("verification notification missing: %d", st.Notifications())
	}

	// QQ email fills the avatar only when it was empty.
	insertCode("123456@qq.com", "333333", 0)
	expectOK(t, post(srv, "email_verify", `{"email":"123456@qq.com","code":"333333"}`, bearer(token)))
	u, _ = st.FindUserByID(ctx, uid)
	if u.Avatar != "https://q1.qlogo.cn/g?b=qq&nk=123456&s=640" {
		t.Fatalf("qq avatar not filled: %q", u.Avatar)
	}

	// max tries
	insertCode("max@example.com", "444444", 5)
	expectErr(t, post(srv, "email_verify", `{"email":"max@example.com","code":"444444"}`, bearer(token)),
		http.StatusBadRequest, 1, "验证码错误次数过多, 请重新获取")

	// Code is consumed before the uniqueness check, matching PHP.
	insertCode("used@example.com", "555555", 0)
	expectErr(t, post(srv, "email_verify", `{"email":"used@example.com","code":"555555"}`, bearer(token)),
		http.StatusBadRequest, 1, "该邮箱已被其他账号使用")
	u, _ = st.FindUserByID(ctx, uid)
	if u.Email != "123456@qq.com" {
		t.Fatalf("email should not change when used by another account: %q", u.Email)
	}
}

var errSendFailed = errors.New("smtp down")

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
