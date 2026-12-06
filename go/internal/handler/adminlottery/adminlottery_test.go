package adminlotteryhandler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/config"
	adminlotteryhandler "github.com/fengling/share-server/internal/handler/adminlottery"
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
	adminlotteryhandler.Register(reg, st)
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

func TestAdminLotteryAuthMatrix(t *testing.T) {
	srv, st := setup(t)
	_, normal := seedUser(t, st, "user", "user")
	_, admin := seedUser(t, st, "root", "admin")
	type ac struct{ name, method string }
	actions := []ac{
		{"admin_lottery_prizes", "GET"}, {"admin_lottery_prize_save", "POST"},
		{"admin_lottery_prize_delete", "POST"}, {"admin_lottery_codes", "GET"},
		{"admin_lottery_codes_import", "POST"}, {"admin_lottery_codes_delete", "POST"},
		{"admin_lottery_config_get", "GET"}, {"admin_lottery_config_set", "POST"},
		{"admin_lottery_window_preview", "GET"}, {"admin_lottery_draws", "GET"},
		{"admin_lottery_quota_set", "POST"}, {"admin_lottery_quota_reset", "POST"},
		{"admin_lottery_quota_reset_all", "POST"}, {"admin_lottery_activity_reset", "POST"},
		{"admin_lottery_quota_all", "POST"},
	}
	for _, a := range actions {
		var anon, norm, adm *httptest.ResponseRecorder
		if a.method == "GET" {
			anon, norm, adm = get(srv, a.name, "", nil), get(srv, a.name, "", bearer(normal)), get(srv, a.name, "", bearer(admin))
		} else {
			anon, norm, adm = post(srv, a.name, `{}`, nil), post(srv, a.name, `{}`, bearer(normal)), post(srv, a.name, `{}`, bearer(admin))
		}
		if anon.Code != http.StatusUnauthorized || decode(t, anon).Msg != "未登录" {
			t.Fatalf("%s anon: %d %s", a.name, anon.Code, anon.Body.String())
		}
		if norm.Code != http.StatusForbidden || decode(t, norm).Msg != "没有权限, 仅管理员可操作" {
			t.Fatalf("%s normal: %d %s", a.name, norm.Code, norm.Body.String())
		}
		if adm.Code == http.StatusUnauthorized || adm.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected: %d %s", a.name, adm.Code, adm.Body.String())
		}
	}
}

func TestAdminPrizesListSaveDelete(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p1 := st.AddLotteryPrize(store.LotteryPrize{Name: "P1", CardType: "天卡", Weight: 0})
	p2 := st.AddLotteryPrize(store.LotteryPrize{Name: "P2", CardType: "周卡", Weight: 5, IsActive: 0})
	c1 := st.AddLotteryCode(p1, "C1")
	_ = st.AddLotteryCode(p1, "C2")
	st.MarkLotteryCodeUsed(c1, uid)
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p1, Code: "C1"})

	e := expectOK(t, get(srv, "admin_lottery_prizes", "", bearer(admin)))
	var list struct {
		List []struct {
			ID     int64 `json:"id"`
			Weight int64 `json:"weight"`
			Total  int64 `json:"total"`
			Used   int64 `json:"used"`
			Left   int64 `json:"left"`
		} `json:"list"`
	}
	if err := json.Unmarshal(e.Data, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.List) != 2 || list.List[0].ID != p1 || list.List[0].Weight != 100 ||
		list.List[0].Total != 2 || list.List[0].Used != 1 || list.List[0].Left != 1 {
		t.Fatalf("prizes: %s", e.Data)
	}
	if list.List[1].ID != p2 || list.List[1].Weight != 5 {
		t.Fatalf("inactive prize must be listed: %s", e.Data)
	}

	e = expectOK(t, post(srv, "admin_lottery_prize_save",
		`{"name":"New","card_type":"月卡","description":"d","sort_order":2,"weight":0}`, bearer(admin)))
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(e.Data, &created)
	if created.ID == 0 {
		t.Fatalf("create prize: %s", e.Data)
	}
	e = expectOK(t, post(srv, "admin_lottery_prize_save",
		`{"id":`+itoa(created.ID)+`,"name":"New2","card_type":"","weight":7}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"weight":7`) {
		t.Fatalf("update prize: %s", e.Data)
	}
	expectErr(t, post(srv, "admin_lottery_prize_save", `{"name":"P1"}`, bearer(admin)),
		http.StatusBadRequest, 1, "奖项名称已存在")
	expectErr(t, post(srv, "admin_lottery_prize_save", `{"name":"X","weight":1001}`, bearer(admin)),
		http.StatusBadRequest, 1, "奖项权重不能超过 1000")
	expectErr(t, post(srv, "admin_lottery_prize_save", `{"name":""}`, bearer(admin)),
		http.StatusBadRequest, 1, "奖项名称不能为空")

	expectErr(t, post(srv, "admin_lottery_prize_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if prizes, _ := st.ListAdminPrizes(t.Context()); len(prizes) != 3 {
		t.Fatal("id<=0 deleted a prize")
	}
	expectErr(t, post(srv, "admin_lottery_prize_delete", `{"id":`+itoa(p1)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "该奖项已有用户中奖, 不能删除")
	e = expectOK(t, post(srv, "admin_lottery_prize_delete", `{"id":`+itoa(p2)+`}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted_codes":0`) {
		t.Fatalf("delete prize: %s", e.Data)
	}
}

func TestAdminCodesListImport(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p1 := st.AddLotteryPrize(store.LotteryPrize{Name: "P1"})
	p2 := st.AddLotteryPrize(store.LotteryPrize{Name: "P2"})
	c1 := st.AddLotteryCode(p1, "CODE0001")
	_ = st.AddLotteryCode(p1, "CODE0002")
	_ = st.AddLotteryCode(p2, "P2CODE01")
	st.MarkLotteryCodeUsed(c1, uid)

	e := expectOK(t, get(srv, "admin_lottery_codes", "", bearer(admin)))
	var d struct {
		List []struct {
			Status       string `json:"status"`
			UserNickname string `json:"user_nickname"`
		} `json:"list"`
		Total  int `json:"total"`
		Unused int `json:"unused"`
		Used   int `json:"used"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 3 || d.Unused != 2 || d.Used != 1 {
		t.Fatalf("codes list: %s", e.Data)
	}
	foundUsed := false
	for _, row := range d.List {
		if row.Status == "used" && row.UserNickname == "alice" {
			foundUsed = true
		}
	}
	if !foundUsed {
		t.Fatalf("used row: %s", e.Data)
	}
	e = expectOK(t, get(srv, "admin_lottery_codes", "status=unused&prize_id="+itoa(p1), bearer(admin)))
	_ = json.Unmarshal(e.Data, &d)
	if d.Total != 1 || d.Unused != 2 || d.Used != 1 {
		t.Fatalf("codes filter: %s", e.Data)
	}

	text := "NEW001\nNEW001\nCODE0002\nbad\nwith space\n"
	e = expectOK(t, post(srv, "admin_lottery_codes_import",
		`{"prize_id":`+itoa(p1)+`,"text":`+strconv.Quote(text)+`}`, bearer(admin)))
	var imp struct {
		Added     int `json:"added"`
		Duplicate int `json:"duplicate"`
		Invalid   int `json:"invalid"`
		Left      int `json:"left"`
	}
	if err := json.Unmarshal(e.Data, &imp); err != nil {
		t.Fatal(err)
	}
	if imp.Added != 1 || imp.Duplicate != 2 || imp.Invalid != 2 || imp.Left != 2 {
		t.Fatalf("import result: %s", e.Data)
	}
	expectErr(t, post(srv, "admin_lottery_codes_import", `{"prize_id":0,"text":"X"}`, bearer(admin)),
		http.StatusBadRequest, 1, "请选择奖项")
	expectErr(t, post(srv, "admin_lottery_codes_import", `{"prize_id":999,"text":"X"}`, bearer(admin)),
		http.StatusBadRequest, 1, "奖项不存在")

	// Large batch (still under httpapi's 2MB JSON body limit).
	var b strings.Builder
	for i := 0; i < 10000; i++ {
		b.WriteString("BULK")
		b.WriteString(pad5(i))
		b.WriteString("\n")
	}
	e = expectOK(t, post(srv, "admin_lottery_codes_import",
		`{"prize_id":`+itoa(p1)+`,"text":`+strconv.Quote(b.String())+`}`, bearer(admin)))
	_ = json.Unmarshal(e.Data, &imp)
	if imp.Added != 10000 || imp.Duplicate != 0 || imp.Invalid != 0 {
		t.Fatalf("large import: %s", e.Data)
	}
}

func pad5(n int) string {
	s := strconv.Itoa(n)
	return strings.Repeat("0", 5-len(s)) + s
}

func TestAdminCodesDeleteSemanticsAndGuards(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	c1 := st.AddLotteryCode(p, "UNUSED1")
	_ = st.AddLotteryCode(p, "UNUSED2")
	used := st.AddLotteryCode(p, "USED1")
	st.MarkLotteryCodeUsed(used, uid)
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "USED1"})

	// Missing/ambiguous status is rejected and deletes nothing.
	expectErr(t, post(srv, "admin_lottery_codes_delete", `{"prize_id":`+itoa(p)+`}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "admin_lottery_codes_delete", `{"prize_id":`+itoa(p)+`,"status":"weird"}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if _, total, _, _, _ := st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10}); total != 3 {
		t.Fatal("missing/invalid status deleted a code")
	}
	// all requires a prize.
	expectErr(t, post(srv, "admin_lottery_codes_delete", `{"status":"all"}`, bearer(admin)),
		http.StatusBadRequest, 1, "请选择奖项")
	if _, total, _, _, _ := st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10}); total != 3 {
		t.Fatal("all without prize deleted a code")
	}
	// status=used really deletes used codes.
	e := expectOK(t, post(srv, "admin_lottery_codes_delete", `{"status":"used"}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted":1`) {
		t.Fatalf("delete used: %s", e.Data)
	}
	if _, total, _, _, _ := st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10}); total != 2 {
		t.Fatal("used delete removed the wrong rows")
	}
	_ = c1
	// status=unused deletes only unused.
	e = expectOK(t, post(srv, "admin_lottery_codes_delete", `{"status":"unused"}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted":2`) {
		t.Fatalf("delete unused: %s", e.Data)
	}
	if _, total, _, _, _ := st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10}); total != 0 {
		t.Fatal("unused delete removed the wrong rows")
	}
	if draws, _, _ := st.ListAdminDraws(t.Context(), 0, "", 0, 10); len(draws) != 1 {
		t.Fatal("status=used/unused must not delete draws")
	}

	// status=all deletes codes and draws for the prize.
	st.AddLotteryCode(p, "AGAIN")
	e = expectOK(t, post(srv, "admin_lottery_codes_delete", `{"prize_id":`+itoa(p)+`,"status":"all"}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"deleted":1`) {
		t.Fatalf("delete all: %s", e.Data)
	}
	if draws, _, _ := st.ListAdminDraws(t.Context(), 0, "", 0, 10); len(draws) != 0 {
		t.Fatal("status=all did not delete draws")
	}
}

func TestAdminLotteryConfigAndPreview(t *testing.T) {
	srv, st := setup(t)
	_, admin := seedUser(t, st, "root", "admin")

	e := expectOK(t, get(srv, "admin_lottery_config_get", "", bearer(admin)))
	var cfg struct {
		Enabled      int    `json:"enabled"`
		Title        string `json:"title"`
		PerUserLimit int    `json:"per_user_limit"`
		Windows      []any  `json:"windows"`
	}
	if err := json.Unmarshal(e.Data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Title != "免费抽卡密" || cfg.PerUserLimit != 1 || cfg.Windows == nil {
		t.Fatalf("default config: %s", e.Data)
	}

	e = expectOK(t, post(srv, "admin_lottery_config_set",
		`{"enabled":1,"title":"T","content":"C","per_user_limit":0,"daily_limit":0,`+
			`"daily_total_limit":1,"daily_reset_time":"1:05","start_date":"2026-01-01","end_date":"2026-12-31"}`, bearer(admin)))
	if err := json.Unmarshal(e.Data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled != 1 || cfg.PerUserLimit != 0 || cfg.Title != "T" {
		t.Fatalf("config set: %s", e.Data)
	}
	if !strings.Contains(string(e.Data), `"daily_reset_time":"01:05"`) {
		t.Fatalf("reset time normalization: %s", e.Data)
	}

	// per_user_limit=0 must stay 0, not be "fixed" to unlimited.
	if !strings.Contains(string(e.Data), `"per_user_limit":0`) {
		t.Fatal("per_user_limit was changed")
	}

	expectErr(t, post(srv, "admin_lottery_config_set", `{"title":"`+strings.Repeat("界", 51)+`"}`, bearer(admin)),
		http.StatusBadRequest, 1, "抽奖标题不能超过 50 个字")
	expectErr(t, post(srv, "admin_lottery_config_set", `{"per_user_limit":10000}`, bearer(admin)),
		http.StatusBadRequest, 1, "每人抽奖次数不能超过 9999")
	expectErr(t, post(srv, "admin_lottery_config_set", `{"daily_reset_time":"25:00"}`, bearer(admin)),
		http.StatusBadRequest, 1, "每日重置时间格式不对, 应该是 HH:MM")
	expectErr(t, post(srv, "admin_lottery_config_set", `{"start_date":"2026-01-02","end_date":"2026-01-01"}`, bearer(admin)),
		http.StatusBadRequest, 1, "结束日期不能早于开始日期")
	expectErr(t, post(srv, "admin_lottery_config_set", `{"windows":[{"start":"10:00","end":"10:00"}]}`, bearer(admin)),
		http.StatusBadRequest, 1, "抽奖时段开始和结束时间不能相同")
	expectErr(t, post(srv, "admin_lottery_config_set", `{"windows":[{"start":"10:00","end":"11:00","days":[8]}]}`, bearer(admin)),
		http.StatusBadRequest, 1, "星期只能是 1-7")

	// Preview carries the window state plus the daily total.
	uid, _ := seedUser(t, st, "alice", "user")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})
	e = expectOK(t, get(srv, "admin_lottery_window_preview", "", bearer(admin)))
	var preview struct {
		Open            bool   `json:"open"`
		ServerTime      string `json:"server_time"`
		DailyTotalLeft  int    `json:"daily_total_left"`
		DailyTotalLimit int    `json:"daily_total_limit"`
	}
	if err := json.Unmarshal(e.Data, &preview); err != nil {
		t.Fatal(err)
	}
	if !preview.Open || preview.ServerTime == "" || preview.DailyTotalLimit != 1 || preview.DailyTotalLeft != 0 {
		t.Fatalf("window preview: %s", e.Data)
	}
}

func TestAdminDrawsList(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p1 := st.AddLotteryPrize(store.LotteryPrize{Name: "P1", CardType: "天卡"})
	p2 := st.AddLotteryPrize(store.LotteryPrize{Name: "P2"})
	st.AddLotteryDraw(store.LotteryDraw{ID: 1, UserID: uid, PrizeID: p1, Code: "CODE1", CreatedAt: "2026-01-01 00:00:00"})
	st.AddLotteryDraw(store.LotteryDraw{ID: 2, UserID: 999, PrizeID: p2, Code: "OTHER", CreatedAt: "2026-01-02 00:00:00"})

	e := expectOK(t, get(srv, "admin_lottery_draws", "prize_id="+itoa(p2), bearer(admin)))
	var d struct {
		List []struct {
			Nickname string `json:"nickname"`
		} `json:"list"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 1 || len(d.List) != 1 || d.List[0].Nickname != "" {
		t.Fatalf("draws filter: %s", e.Data)
	}
	e = expectOK(t, get(srv, "admin_lottery_draws", "keyword=alice", bearer(admin)))
	_ = json.Unmarshal(e.Data, &d)
	if d.Total != 1 {
		t.Fatalf("draws keyword: %s", e.Data)
	}
}

func TestAdminQuotaOperationsAndGuards(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})

	e := expectOK(t, post(srv, "admin_lottery_quota_set", `{"user_id":`+itoa(uid)+`,"quota":5}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"left":4`) {
		t.Fatalf("quota set/left: %s", e.Data)
	}
	expectErr(t, post(srv, "admin_lottery_quota_set", `{"user_id":0}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectErr(t, post(srv, "admin_lottery_quota_set", `{"user_id":9999}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")
	expectErr(t, post(srv, "admin_lottery_quota_set", `{"user_id":`+itoa(uid)+`,"quota":10000}`, bearer(admin)),
		http.StatusBadRequest, 1, "抽奖次数不能超过 9999")

	e = expectOK(t, post(srv, "admin_lottery_quota_reset", `{"user_id":`+itoa(uid)+`,"daily":1}`, bearer(admin)))
	var reset struct {
		Drawn      int `json:"drawn"`
		TodayDrawn int `json:"today_drawn"`
		Left       int `json:"left"`
	}
	if err := json.Unmarshal(e.Data, &reset); err != nil {
		t.Fatal(err)
	}
	if reset.Drawn != 0 || reset.TodayDrawn != 0 || reset.Left != 5 {
		t.Fatalf("quota reset: %s", e.Data)
	}

	// quota_reset_all requires confirm=1 and must not touch users otherwise.
	before, _ := st.GetLotteryUser(t.Context(), uid)
	expectErr(t, post(srv, "admin_lottery_quota_reset_all", `{"daily":1}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	after, _ := st.GetLotteryUser(t.Context(), uid)
	if before.ResetAt == nil || after.ResetAt == nil || *before.ResetAt != *after.ResetAt {
		t.Fatal("quota_reset_all without confirm changed ResetAt")
	}
	e = expectOK(t, post(srv, "admin_lottery_quota_reset_all", `{"daily":1,"confirm":1}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"daily":1`) {
		t.Fatalf("quota reset all: %s", e.Data)
	}

	e = expectOK(t, post(srv, "admin_lottery_quota_all", `{"quota":3}`, bearer(admin)))
	if !strings.Contains(string(e.Data), `"updated":2`) {
		t.Fatalf("quota all: %s", e.Data)
	}
	expectErr(t, post(srv, "admin_lottery_quota_all", `{"quota":10000}`, bearer(admin)),
		http.StatusBadRequest, 1, "抽奖次数不能超过 9999")
	expectErr(t, post(srv, "admin_lottery_quota_reset", `{"user_id":9999}`, bearer(admin)),
		http.StatusBadRequest, 1, "用户不存在")
}

func TestAdminActivityResetGuard(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	code := st.AddLotteryCode(p, "USED")
	st.MarkLotteryCodeUsed(code, uid)
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "USED"})
	_ = st.PushNotification(t.Context(), uid, "winner", "code", "lottery")

	expectErr(t, post(srv, "admin_lottery_activity_reset", `{"mode":"activity"}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	if _, total, _ := st.ListAdminDraws(t.Context(), 0, "", 0, 10); total != 1 {
		t.Fatal("activity_reset without confirm deleted draws")
	}
	codes, _, _, _, _ := st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10})
	if len(codes) != 1 || codes[0].UserID != uid {
		t.Fatal("activity_reset without confirm released codes")
	}
	if len(st.NotificationRows()) != 1 {
		t.Fatal("activity_reset without confirm deleted notifications")
	}

	expectErr(t, post(srv, "admin_lottery_activity_reset", `{"confirm":1,"mode":"bad"}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	e := expectOK(t, post(srv, "admin_lottery_activity_reset", `{"confirm":1,"mode":"activity"}`, bearer(admin)))
	var res struct {
		Mode           string `json:"mode"`
		Users          int    `json:"users"`
		DrawsDeleted   int    `json:"draws_deleted"`
		CodesReleased  int    `json:"codes_released"`
		NoticesDeleted int    `json:"notices_deleted"`
	}
	if err := json.Unmarshal(e.Data, &res); err != nil {
		t.Fatal(err)
	}
	if res.Mode != "activity" || res.Users != 2 || res.DrawsDeleted != 1 || res.CodesReleased != 1 || res.NoticesDeleted != 1 {
		t.Fatalf("activity reset result: %s", e.Data)
	}
	if _, total, _ := st.ListAdminDraws(t.Context(), 0, "", 0, 10); total != 0 {
		t.Fatal("activity reset left draws")
	}
	codes, _, _, _, _ = st.ListAdminCodes(t.Context(), store.AdminCodeFilter{Limit: 10})
	if len(codes) != 1 || codes[0].UserID != 0 {
		t.Fatal("activity reset did not release codes")
	}
	if len(st.NotificationRows()) != 0 {
		t.Fatal("activity reset did not clear lottery notifications")
	}
}

func TestAdminDrawsPagination(t *testing.T) {
	srv, st := setup(t)
	uid, _ := seedUser(t, st, "alice", "user")
	_, admin := seedUser(t, st, "root", "admin")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	for i := 1; i <= 25; i++ {
		st.AddLotteryDraw(store.LotteryDraw{ID: int64(i), UserID: uid, PrizeID: p, Code: "CODE" + pad5(i)})
	}
	e := expectOK(t, get(srv, "admin_lottery_draws", "page=2&page_size=20", bearer(admin)))
	var d struct {
		List     []any `json:"list"`
		Total    int   `json:"total"`
		Page     int   `json:"page"`
		PageSize int   `json:"page_size"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 25 || len(d.List) != 5 || d.Page != 2 || d.PageSize != 20 {
		t.Fatalf("draws pagination: %s", e.Data)
	}
}
