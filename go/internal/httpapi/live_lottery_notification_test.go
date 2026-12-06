package httpapi_test

// Lottery and notification actions. The lottery config is written through the
// admin action first, so the draw path reads a real settings row.

import (
	"net/http"
	"testing"
)

func TestLiveLotteryAndNotification(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("admin_lottery_config_set", func(t *testing.T) {
		var d map[string]any
		dataAs(t, "admin_lottery_config_set", env.do(t, "POST", "admin_lottery_config_set", "",
			`{"enabled":1,"title":"Live","content":"C","per_user_limit":5,"daily_limit":5,"week_limit":5,`+
				`"cooldown_seconds":0,"daily_total_limit":0,"daily_reset_time":"00:00","show_prizes":1,`+
				`"notify_winner":1,"windows_enabled":0}`, env.adminToken).expectOK(t, "admin_lottery_config_set"), &d)
		if d["enabled"].(float64) != 1 {
			t.Fatalf("config: %v", d)
		}
		if got := mustScalarString(t, env.db, "SELECT value FROM settings WHERE `key`='lottery_config'"); got == "" {
			t.Fatal("lottery_config setting not written")
		}
	})

	t.Run("lottery_info", func(t *testing.T) {
		var d struct {
			Enabled int `json:"enabled"`
			Prizes  []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
				Left int    `json:"left"`
			} `json:"prizes"`
			Window struct {
				Open bool `json:"open"`
			} `json:"window"`
		}
		dataAs(t, "lottery_info", env.do(t, "GET", "lottery_info", "", "", env.userToken).expectOK(t, "lottery_info"), &d)
		if d.Enabled != 1 || len(d.Prizes) == 0 || d.Prizes[0].Left <= 0 || !d.Window.Open {
			t.Fatalf("lottery_info: %+v", d)
		}
	})

	t.Run("lottery_records", func(t *testing.T) {
		var d struct {
			List []struct {
				ID        int64  `json:"id"`
				PrizeName string `json:"prize_name"`
				CreatedAt string `json:"created_at"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "lottery_records", env.do(t, "GET", "lottery_records", "page=1&page_size=20", "", env.bobToken).
			expectOK(t, "lottery_records"), &d)
		if d.Total != 1 || len(d.List) != 1 || d.List[0].PrizeName == "" || d.List[0].CreatedAt == "" {
			t.Fatalf("records: %+v", d)
		}
	})

	t.Run("lottery_draw", func(t *testing.T) {
		var d struct {
			DrawID    int64  `json:"draw_id"`
			PrizeID   int64  `json:"prize_id"`
			PrizeName string `json:"prize_name"`
			Code      string `json:"code"`
		}
		dataAs(t, "lottery_draw", env.do(t, "POST", "lottery_draw", "", `{}`, env.userToken).
			expectOK(t, "lottery_draw"), &d)
		if d.DrawID == 0 || d.PrizeID == 0 || d.PrizeName == "" || d.Code == "" {
			t.Fatalf("draw: %+v", d)
		}
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM lottery_draws WHERE id=?", d.DrawID); got != 1 {
			t.Fatalf("lottery_draws rows = %d", got)
		}
	})

	t.Run("notifications", func(t *testing.T) {
		var d struct {
			List []struct {
				ID     int64  `json:"id"`
				Title  string `json:"title"`
				Type   string `json:"type"`
				IsRead int64  `json:"is_read"`
			} `json:"list"`
			Total    int `json:"total"`
			Unread   int `json:"unread"`
			Page     int `json:"page"`
			PageSize int `json:"page_size"`
		}
		dataAs(t, "notifications", env.do(t, "GET", "notifications", "", "", env.adminToken).
			expectOK(t, "notifications"), &d)
		if d.Total != 3 || d.Unread != 2 || len(d.List) != 3 || d.Page != 1 || d.PageSize != 20 {
			t.Fatalf("notifications: %+v", d)
		}
		var r struct {
			Unread int `json:"unread"`
		}
		dataAs(t, "notification_read", env.do(t, "POST", "notification_read", "", `{"id":1}`, env.adminToken).
			expectOK(t, "notification_read"), &r)
		if r.Unread != 1 {
			t.Fatalf("notification_read unread = %d", r.Unread)
		}
		env.do(t, "POST", "notification_delete", "", `{"id":3}`, env.adminToken).expectOK(t, "notification_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM notifications WHERE id=3"); got != 0 {
			t.Fatalf("notification 3 survived delete")
		}
		env.do(t, "GET", "notifications", "", "", "").expectErr(t, "notifications", http.StatusUnauthorized, 401)
	})
}
