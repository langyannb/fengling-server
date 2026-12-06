package httpapi_test

// Admin lottery actions over the real store.

import (
	"net/http"
	"testing"
)

func TestLiveAdminLottery(t *testing.T) {
	env := openLiveEnv(t)

	var createdPrize int64
	t.Run("admin_lottery_prizes_and_save", func(t *testing.T) {
		var d struct {
			List []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"list"`
		}
		dataAs(t, "admin_lottery_prizes", env.do(t, "GET", "admin_lottery_prizes", "", "", env.adminToken).
			expectOK(t, "admin_lottery_prizes"), &d)
		if len(d.List) != 3 || d.List[0].Name == "" {
			t.Fatalf("prizes: %+v", d)
		}
		var created struct{ ID int64 }
		dataAs(t, "admin_lottery_prize_save", env.do(t, "POST", "admin_lottery_prize_save", "",
			`{"name":"LivePrize","card_type":"月卡","description":"d","sort_order":2,"weight":10,"is_active":1}`,
			env.adminToken).expectOK(t, "admin_lottery_prize_save"), &created)
		if created.ID == 0 {
			t.Fatal("prize id 0")
		}
		createdPrize = created.ID
		env.do(t, "POST", "admin_lottery_prize_save", "", `{"id":`+itoa(created.ID)+`,"name":"LivePrize2","weight":7}`,
			env.adminToken).expectOK(t, "admin_lottery_prize_save update")
		if got := mustScalarString(t, env.db, "SELECT name FROM lottery_prizes WHERE id=?", created.ID); got != "LivePrize2" {
			t.Fatalf("lottery_prizes.name = %q", got)
		}
		env.do(t, "POST", "admin_lottery_prize_save", "", `{"name":"LivePrize2"}`, env.adminToken).
			expectErr(t, "prize duplicate name", http.StatusBadRequest, 1)
		var page struct {
			List []map[string]any `json:"list"`
		}
		dataAs(t, "admin_lottery_codes page", env.do(t, "GET", "admin_lottery_codes", "page=0&page_size=999", "", env.adminToken).
			expectOK(t, "admin_lottery_codes page"), &page)
		if len(page.List) > 100 || len(page.List) == 0 {
			t.Fatalf("codes page clamp returned %d rows", len(page.List))
		}
	})

	t.Run("admin_lottery_codes_and_import", func(t *testing.T) {
		var d struct {
			List []struct {
				ID      int64  `json:"id"`
				Code    string `json:"code"`
				PrizeNm string `json:"prize_name"`
			} `json:"list"`
			Total  int `json:"total"`
			Unused int `json:"unused"`
			Used   int `json:"used"`
		}
		dataAs(t, "admin_lottery_codes", env.do(t, "GET", "admin_lottery_codes", "", "", env.adminToken).
			expectOK(t, "admin_lottery_codes"), &d)
		if d.Total != 4 || d.Unused != 3 || d.Used != 1 || len(d.List) != 4 {
			t.Fatalf("codes: %+v", d)
		}
		var imp struct {
			Added     int `json:"added"`
			Duplicate int `json:"duplicate"`
			Invalid   int `json:"invalid"`
			Left      int `json:"left"`
		}
		body := `{"prize_id":1,"text":"NEW001\nNEW001\nCODE0002\nbad\nwith space\n"}`
		dataAs(t, "admin_lottery_codes_import", env.do(t, "POST", "admin_lottery_codes_import", "", body,
			env.adminToken).expectOK(t, "admin_lottery_codes_import"), &imp)
		if imp.Added != 2 || imp.Duplicate != 1 || imp.Invalid != 2 {
			t.Fatalf("import: %+v", imp)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM lottery_codes WHERE prize_id=1 AND code='NEW001'"); n != 1 {
			t.Fatalf("NEW001 rows = %d", n)
		}
		var del struct {
			Deleted int `json:"deleted"`
		}
		dataAs(t, "admin_lottery_codes_delete", env.do(t, "POST", "admin_lottery_codes_delete", "", `{"status":"used"}`,
			env.adminToken).expectOK(t, "admin_lottery_codes_delete"), &del)
		if del.Deleted != 1 {
			t.Fatalf("codes_delete: %+v", del)
		}
	})

	t.Run("admin_lottery_config_and_preview", func(t *testing.T) {
		var cfg map[string]any
		dataAs(t, "admin_lottery_config_get", env.do(t, "GET", "admin_lottery_config_get", "", "", env.adminToken).
			expectOK(t, "admin_lottery_config_get"), &cfg)
		if cfg["enabled"] == nil {
			t.Fatalf("config get: %v", cfg)
		}
		dataAs(t, "admin_lottery_config_set", env.do(t, "POST", "admin_lottery_config_set", "",
			`{"enabled":1,"title":"T","content":"C","per_user_limit":5,"daily_limit":5,"daily_total_limit":0,`+
				`"daily_reset_time":"01:05","start_date":"2026-01-01","end_date":"2026-12-31","show_prizes":1}`,
			env.adminToken).expectOK(t, "admin_lottery_config_set"), &cfg)
		if cfg["enabled"].(float64) != 1 || cfg["title"] != "T" {
			t.Fatalf("config set: %v", cfg)
		}
		var pv struct {
			Open            bool   `json:"open"`
			ServerTime      string `json:"server_time"`
			DailyTotalLimit int    `json:"daily_total_limit"`
		}
		dataAs(t, "admin_lottery_window_preview", env.do(t, "GET", "admin_lottery_window_preview", "", "", env.adminToken).
			expectOK(t, "admin_lottery_window_preview"), &pv)
		if !pv.Open || pv.ServerTime == "" {
			t.Fatalf("preview: %+v", pv)
		}
	})

	t.Run("admin_lottery_draws", func(t *testing.T) {
		var d struct {
			List []struct {
				ID        int64  `json:"id"`
				CreatedAt string `json:"created_at"`
				Nickname  string `json:"nickname"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_lottery_draws", env.do(t, "GET", "admin_lottery_draws", "page=1&page_size=20", "",
			env.adminToken).expectOK(t, "admin_lottery_draws"), &d)
		if d.Total != 1 || len(d.List) != 1 || d.List[0].CreatedAt == "" || d.List[0].Nickname == "" {
			t.Fatalf("draws: %+v", d)
		}
	})

	t.Run("admin_lottery_quota", func(t *testing.T) {
		var set struct {
			Left  int `json:"left"`
			Quota int `json:"quota"`
		}
		dataAs(t, "admin_lottery_quota_set", env.do(t, "POST", "admin_lottery_quota_set", "", `{"user_id":2,"quota":5}`,
			env.adminToken).expectOK(t, "admin_lottery_quota_set"), &set)
		if set.Quota != 5 || set.Left != 5 {
			t.Fatalf("quota set: %+v", set)
		}
		var reset struct {
			Left       int `json:"left"`
			TodayDrawn int `json:"today_drawn"`
		}
		dataAs(t, "admin_lottery_quota_reset", env.do(t, "POST", "admin_lottery_quota_reset", "",
			`{"user_id":2,"daily":1}`, env.adminToken).expectOK(t, "admin_lottery_quota_reset"), &reset)
		if reset.Left != 5 || reset.TodayDrawn != 0 {
			t.Fatalf("quota reset: %+v", reset)
		}
		env.do(t, "POST", "admin_lottery_quota_reset_all", "", `{"daily":1,"confirm":1}`, env.adminToken).
			expectOK(t, "admin_lottery_quota_reset_all")
		var all struct {
			Updated int `json:"updated"`
		}
		dataAs(t, "admin_lottery_quota_all", env.do(t, "POST", "admin_lottery_quota_all", "", `{"quota":3}`,
			env.adminToken).expectOK(t, "admin_lottery_quota_all"), &all)
		if all.Updated < 2 {
			t.Fatalf("quota all: %+v", all)
		}
	})

	t.Run("admin_lottery_prize_delete", func(t *testing.T) {
		env.do(t, "POST", "admin_lottery_prize_delete", "", `{"id":`+itoa(createdPrize)+`}`, env.adminToken).
			expectOK(t, "admin_lottery_prize_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM lottery_prizes WHERE id=?", createdPrize); got != 0 {
			t.Fatalf("prize survived delete")
		}
	})

	t.Run("admin_lottery_activity_reset", func(t *testing.T) {
		var res struct {
			Mode           string `json:"mode"`
			DrawsDeleted   int    `json:"draws_deleted"`
			CodesReleased  int    `json:"codes_released"`
			NoticesDeleted int    `json:"notices_deleted"`
		}
		dataAs(t, "admin_lottery_activity_reset", env.do(t, "POST", "admin_lottery_activity_reset", "",
			`{"confirm":1,"mode":"activity"}`, env.adminToken).expectOK(t, "admin_lottery_activity_reset"), &res)
		if res.Mode != "activity" || res.DrawsDeleted != 1 {
			t.Fatalf("activity_reset: %+v", res)
		}
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM lottery_draws"); got != 0 {
			t.Fatalf("draws left = %d", got)
		}
	})

	t.Run("admin_lottery_errors", func(t *testing.T) {
		env.do(t, "POST", "admin_lottery_prize_save", "", `{"name":""}`, env.adminToken).
			expectErr(t, "admin_lottery_prize_save", http.StatusBadRequest, 1)
		env.do(t, "GET", "admin_lottery_prizes", "", "", env.userToken).
			expectErr(t, "admin_lottery_prizes", http.StatusForbidden, 403)
		env.do(t, "GET", "admin_lottery_prizes", "", "", "").
			expectErr(t, "admin_lottery_prizes", http.StatusUnauthorized, 401)
	})
}
