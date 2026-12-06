package httpapi_test

// Admin user and video actions over the real store.

import (
	"net/http"
	"testing"
)

func TestLiveAdminUsersAndVideo(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("admin_users", func(t *testing.T) {
		var d struct {
			List []struct {
				ID       int64  `json:"id"`
				Username string `json:"username"`
				Role     string `json:"role"`
				Created  string `json:"created_at"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_users", env.do(t, "GET", "admin_users", "page=1&page_size=2", "", env.adminToken).
			expectOK(t, "admin_users"), &d)
		if d.Total != 4 || len(d.List) != 2 || d.List[0].Created == "" {
			t.Fatalf("admin_users: %+v", d)
		}
	})

	t.Run("admin_user_save", func(t *testing.T) {
		env.do(t, "POST", "admin_user_save", "", `{"id":3,"email":"bob2@example.com","bio":"hello","is_active":1}`,
			env.adminToken).expectOK(t, "admin_user_save")
		if got := mustScalarString(t, env.db, "SELECT email FROM users WHERE id=3"); got != "bob2@example.com" {
			t.Fatalf("users.email = %q", got)
		}
		if got := mustScalarInt(t, env.db, "SELECT email_verified FROM users WHERE id=3"); got != 0 {
			t.Fatalf("email_verified = %d, want 0 after email change", got)
		}
		// Duplicate email is a MySQL 1062 mapped to a business error.
		env.do(t, "POST", "admin_user_save", "", `{"id":3,"email":"alice@example.com"}`, env.adminToken).
			expectErr(t, "admin_user_save duplicate email", http.StatusBadRequest, 1)
		// page=0 and an oversized page_size must clamp, not fail.
		var page struct {
			List []map[string]any `json:"list"`
		}
		dataAs(t, "admin_users page clamp", env.do(t, "GET", "admin_users", "page=0&page_size=999", "", env.adminToken).
			expectOK(t, "admin_users page clamp"), &page)
		if len(page.List) > 100 || len(page.List) == 0 {
			t.Fatalf("page clamp returned %d rows", len(page.List))
		}
	})

	t.Run("admin_user_delete", func(t *testing.T) {
		env.do(t, "POST", "admin_user_delete", "", `{"id":4}`, env.adminToken).expectOK(t, "admin_user_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM users WHERE id=4"); got != 0 {
			t.Fatalf("user 4 survived delete")
		}
	})

	t.Run("admin_video_config", func(t *testing.T) {
		var cfg struct {
			Enabled      int `json:"enabled"`
			MaxMB        int `json:"max_mb"`
			TotalLimitMB int `json:"total_limit_mb"`
			KeepDays     int `json:"keep_days"`
		}
		dataAs(t, "admin_video_config_get", env.do(t, "GET", "admin_video_config_get", "", "", env.adminToken).
			expectOK(t, "admin_video_config_get"), &cfg)
		if cfg.MaxMB <= 0 || cfg.TotalLimitMB <= 0 {
			t.Fatalf("defaults: %+v", cfg)
		}
		dataAs(t, "admin_video_config_set", env.do(t, "POST", "admin_video_config_set", "",
			`{"enabled":0,"max_mb":200,"total_limit_mb":800,"keep_days":7,"auto_clean":0}`,
			env.adminToken).expectOK(t, "admin_video_config_set"), &cfg)
		if cfg.Enabled != 0 || cfg.MaxMB != 200 || cfg.TotalLimitMB != 800 || cfg.KeepDays != 7 {
			t.Fatalf("saved config: %+v", cfg)
		}
	})

	t.Run("admin_video_usage_and_clean", func(t *testing.T) {
		var usage struct {
			Count      int   `json:"count"`
			TotalBytes int64 `json:"total_bytes"`
			Config     struct {
				TotalLimitMB int `json:"total_limit_mb"`
			} `json:"config"`
		}
		dataAs(t, "admin_video_usage", env.do(t, "GET", "admin_video_usage", "", "", env.adminToken).
			expectOK(t, "admin_video_usage"), &usage)
		if usage.Count < 1 || usage.TotalBytes < 1 || usage.Config.TotalLimitMB == 0 {
			t.Fatalf("usage: %+v", usage)
		}
		var res struct {
			Deleted int    `json:"deleted"`
			Visited int    `json:"visited"`
			Mode    string `json:"mode"`
		}
		dataAs(t, "admin_video_clean", env.do(t, "POST", "admin_video_clean", "", `{"mode":"all"}`, env.adminToken).
			expectOK(t, "admin_video_clean"), &res)
		if res.Deleted < 1 || res.Mode != "all" {
			t.Fatalf("clean: %+v", res)
		}
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_messages WHERE video <> ''"); got != 0 {
			t.Fatalf("video rows left = %d", got)
		}
		env.do(t, "POST", "admin_video_clean", "", `{"mode":"bad"}`, env.adminToken).
			expectErr(t, "admin_video_clean", http.StatusBadRequest, 1)
	})
}
