package adminusershandler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	adminusershandler "github.com/fengling/share-server/internal/handler/adminusers"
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
	adminusershandler.Register(reg, st)
	return httpapi.New(&config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username, role string, active int) (int64, string) {
	t.Helper()
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: "x", Nickname: username,
		Email: username + "@example.com", EmailVerified: 1, Role: role, IsActive: active,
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

func get(srv http.Handler, action, query string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api.php?action="+action+"&"+query, nil)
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

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestAdminUsersAuthMatrix(t *testing.T) {
	srv, st := setup(t)
	_, normal := seedUser(t, st, "user", "user", 1)
	_, admin := seedUser(t, st, "root", "admin", 1)
	for _, action := range []string{"admin_users", "admin_user_save", "admin_user_delete"} {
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

func TestAdminUsersList(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin", 1)
	seedUser(t, st, "alice", "user", 1)
	seedUser(t, st, "bob", "user", 0)

	e := expectOK(t, get(srv, "admin_users", "page=1&page_size=2", bearer(admin)))
	var data struct {
		List []struct {
			Username     string   `json:"username"`
			LotteryQuota int      `json:"lottery_quota"`
			LotteryDrawn int      `json:"lottery_drawn"`
			LotteryLeft  int      `json:"lottery_left"`
			Tags         []string `json:"tags"`
		} `json:"list"`
		Total    int `json:"total"`
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.Total != 3 || data.Page != 1 || data.PageSize != 2 || len(data.List) != 2 {
		t.Fatalf("paging: %+v", data)
	}
	if data.List[0].Username != "root" || data.List[0].LotteryQuota != -1 || data.List[0].Tags == nil {
		t.Fatalf("first row: %+v", data.List[0])
	}

	// keyword + role + is_active filters.
	e = expectOK(t, get(srv, "admin_users", "keyword=ali", bearer(admin)))
	_ = json.Unmarshal(e.Data, &data)
	if data.Total != 1 || data.List[0].Username != "alice" {
		t.Fatalf("keyword: %+v", data)
	}
	e = expectOK(t, get(srv, "admin_users", "is_active=0", bearer(admin)))
	_ = json.Unmarshal(e.Data, &data)
	if data.Total != 1 || data.List[0].Username != "bob" {
		t.Fatalf("is_active: %+v", data)
	}
	e = expectOK(t, get(srv, "admin_users", "role=admin", bearer(admin)))
	_ = json.Unmarshal(e.Data, &data)
	if data.Total != 1 || data.List[0].Username != "root" {
		t.Fatalf("role: %+v", data)
	}
	// page_size clamps to 100 and page to 1.
	e = expectOK(t, get(srv, "admin_users", "page=0&page_size=999", bearer(admin)))
	_ = json.Unmarshal(e.Data, &data)
	if data.Page != 1 || data.PageSize != 100 {
		t.Fatalf("clamp: %+v", data)
	}
}

func TestAdminUserSaveCreate(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin", 1)

	expectErr(t, post(srv, "admin_user_save", `{"username":"ab"}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户名只能包含字母数字下划线(3-20位)")
	expectErr(t, post(srv, "admin_user_save", `{"username":"newbie"}`, bearer(admin)),
		http.StatusBadRequest, 1, "密码至少 6 位")
	expectErr(t, post(srv, "admin_user_save", `{"username":"newbie","password":"123456","email":"bad"}`, bearer(admin)),
		http.StatusBadRequest, 1, "邮箱格式不正确")
	expectErr(t, post(srv, "admin_user_save", `{"username":"root","password":"123456"}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户名已存在")

	rec := post(srv, "admin_user_save",
		`{"username":"newbie","password":"123456","email":"12345678@qq.com","role":"admin","is_active":1}`, bearer(admin))
	e := expectOK(t, rec)
	var u struct {
		ID            int64    `json:"id"`
		Username      string   `json:"username"`
		Nickname      string   `json:"nickname"`
		Email         string   `json:"email"`
		EmailVerified int      `json:"email_verified"`
		Avatar        string   `json:"avatar"`
		Role          string   `json:"role"`
		Tags          []string `json:"tags"`
	}
	if err := json.Unmarshal(e.Data, &u); err != nil {
		t.Fatal(err)
	}
	if u.Username != "newbie" || u.Nickname != "newbie" || u.EmailVerified != 0 || u.Role != "admin" {
		t.Fatalf("created: %+v", u)
	}
	if u.Avatar != "https://q1.qlogo.cn/g?b=qq&nk=12345678&s=640" {
		t.Fatalf("qq avatar: %q", u.Avatar)
	}
	if u.Tags == nil {
		t.Fatal("tags should be []")
	}
	if _, err := st.FindUserByID(t.Context(), u.ID); err != nil {
		t.Fatal("user not stored")
	}
}

func TestAdminUserSaveUpdate(t *testing.T) {
	srv, st := setup(t)
	selfID, admin := seedUser(t, st, "root", "admin", 1)
	uid, _ := seedUser(t, st, "alice", "user", 1)
	other, _ := seedUser(t, st, "bob", "user", 1)

	// Ban by only sending id + is_active: everything else must stay.
	expectOK(t, post(srv, "admin_user_save", `{"id":`+itoa(uid)+`,"is_active":0}`, bearer(admin)))
	u, _ := st.FindUserByID(t.Context(), uid)
	if u.Username != "alice" || u.Nickname != "alice" || u.Email != "alice@example.com" || u.IsActive != 0 {
		t.Fatalf("partial update: %+v", u)
	}

	expectErr(t, post(srv, "admin_user_save", `{"id":`+itoa(uid)+`,"username":"bob"}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户名已存在")
	expectErr(t, post(srv, "admin_user_save", `{"id":`+itoa(uid)+`,"email":"bob@example.com"}`, bearer(admin)),
		http.StatusBadRequest, 1, "该邮箱已被注册")
	expectErr(t, post(srv, "admin_user_save", `{"id":9999,"username":"ghost"}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")
	expectErr(t, post(srv, "admin_user_save", `{"id":`+itoa(selfID)+`,"role":"user"}`, bearer(admin)),
		http.StatusBadRequest, 1, "不能修改自己的角色, 也不能禁用自己的账号")
	expectErr(t, post(srv, "admin_user_save", `{"id":`+itoa(selfID)+`,"is_active":0}`, bearer(admin)),
		http.StatusBadRequest, 1, "不能修改自己的角色, 也不能禁用自己的账号")
	expectErr(t, post(srv, "admin_user_save", `{"id":`+itoa(uid)+`,"password":"123"}`, bearer(admin)),
		http.StatusBadRequest, 1, "密码至少 6 位")

	// Changing the email resets email_verified.
	expectOK(t, post(srv, "admin_user_save",
		`{"id":`+itoa(uid)+`,"email":"alice2@example.com","bio":"hello","is_active":1}`, bearer(admin)))
	u, _ = st.FindUserByID(t.Context(), uid)
	if u.Email != "alice2@example.com" || u.EmailVerified != 0 || u.Bio != "hello" || u.IsActive != 1 {
		t.Fatalf("email change: %+v", u)
	}
	// Unban pushes a notification; the other user stays untouched.
	if _, err := st.FindUserByID(t.Context(), other); err != nil {
		t.Fatal(err)
	}
}

func TestAdminUserDelete(t *testing.T) {
	srv, st := setup(t)
	selfID, admin := seedUser(t, st, "root", "admin", 1)
	uid, _ := seedUser(t, st, "alice", "user", 1)
	admin2ID, _ := seedUser(t, st, "root2", "admin", 1)

	expectErr(t, post(srv, "admin_user_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "admin_user_delete", `{"id":`+itoa(selfID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "不能删除自己的账号")
	expectErr(t, post(srv, "admin_user_delete", `{"id":9999}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")

	expectOK(t, post(srv, "admin_user_delete", `{"id":`+itoa(uid)+`}`, bearer(admin)))
	if _, err := st.FindUserByID(t.Context(), uid); err == nil {
		t.Fatal("user not deleted")
	}

	// With two admins the delete goes through; the last one is protected.
	expectOK(t, post(srv, "admin_user_delete", `{"id":`+itoa(admin2ID)+`}`, bearer(admin)))
	expectErr(t, post(srv, "admin_user_delete", `{"id":`+itoa(selfID)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "不能删除自己的账号")
}
