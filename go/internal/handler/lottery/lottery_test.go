package lotteryhandler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fengling/share-server/internal/config"
	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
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
	lotteryhandler.Register(reg, st)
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

func TestLotteryRegistry(t *testing.T) {
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	lotteryhandler.Register(reg, st)
	impl, total := reg.Stats()
	if total != 135 || impl != 3 {
		t.Fatalf("impl/total = %d/%d, want 3/135", impl, total)
	}
}

func TestLotteryInfo(t *testing.T) {
	srv, st := setup(t)
	uid, token := seedUser(t, st, "alice")
	now := time.Now().Format("2006-01-02 15:04:05")
	st.SetSetting("lottery_config", `{"enabled":1,"title":"抽卡","content":"c","per_user_limit":2,`+
		`"daily_limit":3,"week_limit":4,"cooldown_seconds":60,"daily_total_limit":5,"show_prizes":1}`)
	p1 := st.AddLotteryPrize(store.LotteryPrize{Name: "P1", CardType: "天卡", Weight: 0})
	p2 := st.AddLotteryPrize(store.LotteryPrize{Name: "P2", CardType: "周卡", Weight: 5})
	st.AddLotteryCode(p1, "C1")
	st.AddLotteryCode(p1, "C2")
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p1, Code: "OLD", CreatedAt: now})
	_ = p2

	e := expectOK(t, get(srv, "lottery_info", "", bearer(token)))
	var d struct {
		Enabled        int `json:"enabled"`
		MyQuota        int `json:"my_quota"`
		MyDrawn        int `json:"my_drawn"`
		MyTodayDrawn   int `json:"my_today_drawn"`
		MyTodayLeft    int `json:"my_today_left"`
		MyWeekLeft     int `json:"my_week_left"`
		DailyTotalLeft int `json:"daily_total_left"`
		CooldownLeft   int `json:"cooldown_left"`
		Prizes         []struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Left   int    `json:"left"`
			Weight int    `json:"weight"`
		} `json:"prizes"`
		Records []struct {
			ID int64 `json:"id"`
		} `json:"records"`
		Window struct {
			Open   bool   `json:"open"`
			Reason string `json:"reason"`
		} `json:"window"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Enabled != 1 || d.MyQuota != 1 || d.MyDrawn != 1 || d.MyTodayDrawn != 1 ||
		d.MyTodayLeft != 2 || d.MyWeekLeft != 3 || d.DailyTotalLeft != 4 {
		t.Fatalf("info counts: %s", e.Data)
	}
	if d.CooldownLeft <= 0 || !d.Window.Open || d.Window.Reason != "open" {
		t.Fatalf("cooldown/window: %s", e.Data)
	}
	if len(d.Prizes) != 1 || d.Prizes[0].ID != p1 || d.Prizes[0].Left != 2 || d.Prizes[0].Weight != 100 {
		t.Fatalf("prizes should skip stock 0 and normalize weight: %s", e.Data)
	}
	if len(d.Records) != 1 {
		t.Fatalf("records: %s", e.Data)
	}

	// show_prizes=0 hides the list, per_user_limit=0 means zero draws.
	st.SetSetting("lottery_config", `{"enabled":1,"show_prizes":0,"per_user_limit":0,"daily_limit":0,"daily_total_limit":0}`)
	e = expectOK(t, get(srv, "lottery_info", "", bearer(token)))
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Prizes) != 0 || d.MyQuota != 0 || d.MyTodayLeft != -1 || d.DailyTotalLeft != -1 {
		t.Fatalf("show_prizes/per_user_limit=0: %s", e.Data)
	}
}

func TestLotteryRecords(t *testing.T) {
	srv, st := setup(t)
	uid, token := seedUser(t, st, "alice")
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P", CardType: "月卡"})
	for i := 1; i <= 25; i++ {
		st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: fmt.Sprintf("C%02d", i)})
	}
	expectErr(t, get(srv, "lottery_records", "", nil), http.StatusUnauthorized, 401, "登录已失效")
	e := expectOK(t, get(srv, "lottery_records", "page=1&page_size=20", bearer(token)))
	var d struct {
		List []struct {
			ID        int64  `json:"id"`
			PrizeName string `json:"prize_name"`
			CardType  string `json:"card_type"`
		} `json:"list"`
		Total    int `json:"total"`
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Total != 25 || len(d.List) != 20 || d.List[0].ID != 25 || d.Page != 1 || d.PageSize != 20 {
		t.Fatalf("records page 1: %s", e.Data)
	}
	if d.List[0].PrizeName != "P" || d.List[0].CardType != "月卡" {
		t.Fatalf("record join: %s", e.Data)
	}
	e = expectOK(t, get(srv, "lottery_records", "page=2&page_size=20", bearer(token)))
	_ = json.Unmarshal(e.Data, &d)
	if len(d.List) != 5 || d.List[0].ID != 5 {
		t.Fatalf("records page 2: %s", e.Data)
	}
}

func TestLotteryDrawErrors(t *testing.T) {
	mk := func(t *testing.T, cfg string) (*httpapi.Server, *store.Memory, int64, string) {
		srv, st := setup(t)
		uid, token := seedUser(t, st, "u"+itoa(time.Now().UnixNano()))
		st.SetSetting("lottery_config", cfg)
		return srv, st, uid, token
	}
	drawErr := func(srv http.Handler, token, msg string) {
		expectErr(t, post(srv, "lottery_draw", `{}`, bearer(token)), http.StatusBadRequest, 1, msg)
	}

	srv, _, _, token := mk(t, `{"enabled":0}`)
	drawErr(srv, token, "抽奖活动已关闭")

	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	srv, _, _, token = mk(t, `{"enabled":1,"start_date":"`+tomorrow+`"}`)
	drawErr(srv, token, "抽奖活动还没开始")
	srv, _, _, token = mk(t, `{"enabled":1,"end_date":"`+yesterday+`"}`)
	drawErr(srv, token, "抽奖活动已经结束")

	now := time.Now()
	start := now.Add(time.Hour).Format("15:04")
	end := now.Add(2 * time.Hour).Format("15:04")
	srv, _, _, token = mk(t, `{"enabled":1,"windows_enabled":1,"windows":[{"start":"`+start+`","end":"`+end+`","days":[]}]}`)
	rec := post(srv, "lottery_draw", `{}`, bearer(token))
	if rec.Code != http.StatusBadRequest || !strings.HasPrefix(decode(t, rec).Msg, "现在不在抽奖时间内") {
		t.Fatalf("outside window: %d %s", rec.Code, rec.Body.String())
	}

	srv, st, uid, token := mk(t, `{"enabled":1,"per_user_limit":5,"cooldown_seconds":60}`)
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryCode(p, "C")
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})
	rec = post(srv, "lottery_draw", `{}`, bearer(token))
	if !strings.Contains(decode(t, rec).Msg, "抽得太快啦, 请 ") {
		t.Fatalf("cooldown: %s", rec.Body.String())
	}

	// daily total limit, counted across users
	srv, st, _, token = mk(t, `{"enabled":1,"daily_total_limit":1}`)
	p = st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryCode(p, "C")
	st.AddLotteryDraw(store.LotteryDraw{UserID: 999, PrizeID: p, Code: "X"})
	drawErr(srv, token, "今天的奖品已经发完了, 明天再来")

	// per-user daily limit
	srv, st, uid, token = mk(t, `{"enabled":1,"daily_limit":1,"per_user_limit":5}`)
	p = st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryCode(p, "C")
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})
	drawErr(srv, token, "今天的抽奖次数已用完, 明天再来")

	// per-user weekly limit (daily unlimited)
	srv, st, uid, token = mk(t, `{"enabled":1,"week_limit":1,"per_user_limit":5}`)
	p = st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryCode(p, "C")
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})
	drawErr(srv, token, "本周的抽奖次数已用完, 下周再来")

	// total quota
	srv, st, uid, token = mk(t, `{"enabled":1,"per_user_limit":1}`)
	p = st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	st.AddLotteryCode(p, "C")
	st.AddLotteryDraw(store.LotteryDraw{UserID: uid, PrizeID: p, Code: "X"})
	drawErr(srv, token, "你的抽奖次数已用完")

	// no prior draws but per_user_limit=0 also means zero
	srv, _, _, token = mk(t, `{"enabled":1,"per_user_limit":0}`)
	drawErr(srv, token, "你的抽奖次数已用完")

	// empty stock uses empty_text
	srv, _, _, token = mk(t, `{"enabled":1,"per_user_limit":1,"empty_text":"没货了"}`)
	drawErr(srv, token, "没货了")
}

func TestLotteryDrawSuccessAndNotification(t *testing.T) {
	srv, st := setup(t)
	uid, token := seedUser(t, st, "alice")
	st.SetSetting("lottery_config", `{"enabled":1,"per_user_limit":1,"notify_winner":1}`)
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "大奖", CardType: "月卡", Weight: 0})
	st.AddLotteryCode(p, "SECRET")

	e := expectOK(t, post(srv, "lottery_draw", `{}`, bearer(token)))
	var d struct {
		DrawID         int64  `json:"draw_id"`
		PrizeID        int64  `json:"prize_id"`
		PrizeName      string `json:"prize_name"`
		CardType       string `json:"card_type"`
		Code           string `json:"code"`
		Left           int    `json:"left"`
		MyTodayLeft    int    `json:"my_today_left"`
		MyWeekLeft     int    `json:"my_week_left"`
		DailyTotalLeft int    `json:"daily_total_left"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.DrawID == 0 || d.PrizeID != p || d.Code != "SECRET" || d.CardType != "月卡" ||
		d.Left != 0 || d.MyTodayLeft != -1 || d.MyWeekLeft != -1 || d.DailyTotalLeft != -1 {
		t.Fatalf("draw response: %s", e.Data)
	}
	recs, total, _ := st.ListLotteryRecords(t.Context(), uid, 0, 10)
	if total != 1 || recs[0].Code != "SECRET" {
		t.Fatalf("draw not stored: %+v", recs)
	}
	found := false
	for _, n := range st.NotificationRows() {
		if n.UserID == uid && n.Type == "lottery" && strings.Contains(n.Content, "SECRET") {
			found = true
		}
	}
	if !found {
		t.Fatalf("winner notification missing: %+v", st.NotificationRows())
	}

	// No stock left: the configured empty_text is returned.
	st.SetSetting("lottery_config", `{"enabled":1,"per_user_limit":2,"empty_text":"奖品已抽完, 请稍后再来"}`)
	expectErr(t, post(srv, "lottery_draw", `{}`, bearer(token)),
		http.StatusBadRequest, 1, "奖品已抽完, 请稍后再来")
}

func TestLotteryDrawConcurrentQuota(t *testing.T) {
	srv, st := setup(t)
	uid, token := seedUser(t, st, "racer")
	st.SetSetting("lottery_config", `{"enabled":1,"per_user_limit":1}`)
	p := st.AddLotteryPrize(store.LotteryPrize{Name: "P"})
	for i := 0; i < 8; i++ {
		st.AddLotteryCode(p, fmt.Sprintf("CODE%d", i))
	}

	const n = 8
	var wg sync.WaitGroup
	results := make([]int, n)
	messages := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := post(srv, "lottery_draw", `{}`, bearer(token))
			results[i] = rec.Code
			if rec.Code != http.StatusOK {
				var e envelope
				_ = json.Unmarshal(rec.Body.Bytes(), &e)
				messages[i] = e.Msg
			}
		}(i)
	}
	wg.Wait()

	success := 0
	for i, code := range results {
		if code == http.StatusOK {
			success++
		} else if messages[i] != "你的抽奖次数已用完" {
			t.Fatalf("unexpected failure %d: %d %q", i, code, messages[i])
		}
	}
	if success != 1 {
		t.Fatalf("successful draws = %d, want exactly 1", success)
	}
	if _, total, _ := st.ListLotteryRecords(t.Context(), uid, 0, 10); total != 1 {
		t.Fatalf("draws stored = %d, want 1", total)
	}
	prizes, _ := st.ListLotteryPrizes(t.Context())
	if len(prizes) != 1 || prizes[0].Left != 7 {
		t.Fatalf("stock after concurrent draw: %+v", prizes)
	}
}
