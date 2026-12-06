package httpapi_test

// Player cache/report/upstream actions over the real store. player_query hits
// the cache row, so no outbound request is made.

import (
	"net/http"
	"testing"
)

func TestLivePlayer(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("report_key", func(t *testing.T) {
		var set map[string]any
		dataAs(t, "admin_player_report_key_set", env.do(t, "POST", "admin_player_report_key_set", "",
			`{"key":"0123456789abcdef"}`, env.adminToken).expectOK(t, "admin_player_report_key_set"), &set)
		var got struct {
			Key string `json:"key"`
		}
		dataAs(t, "admin_player_report_key_get", env.do(t, "GET", "admin_player_report_key_get", "", "", env.adminToken).
			expectOK(t, "admin_player_report_key_get"), &got)
		if got.Key == "" || got.Key == "0123456789abcdef" {
			t.Fatalf("report key should be masked/stored, got %q", got.Key)
		}
	})

	t.Run("upstream", func(t *testing.T) {
		env.do(t, "POST", "admin_player_api_set", "", `{"url":""}`, env.adminToken).expectOK(t, "admin_player_api_set")
		var d map[string]any
		dataAs(t, "admin_player_api_get", env.do(t, "GET", "admin_player_api_get", "", "", env.adminToken).
			expectOK(t, "admin_player_api_get"), &d)
		if d["config"] == nil {
			t.Fatalf("api get: %v", d)
		}
	})

	t.Run("cache_set_query_delete", func(t *testing.T) {
		var set map[string]any
		dataAs(t, "admin_player_cache_set", env.do(t, "POST", "admin_player_cache_set", "",
			`{"qiu_id":"5005","username":"U","avatar":"https://a/x.png","rank":7,"rank_text":"acc-5","level":"王者","max_level":"王者","record":{"wins":3}}`,
			env.adminToken).expectOK(t, "admin_player_cache_set"), &set)
		if got := mustScalarString(t, env.db, "SELECT username FROM player_cache WHERE qiu_id='5005'"); got != "U" {
			t.Fatalf("player_cache.username = %q", got)
		}
		var q map[string]any
		dataAs(t, "player_query", env.do(t, "POST", "player_query", "", `{"query":"5005"}`, "").
			expectOKMsg(t, "player_query", "ok"), &q)
		if q["qiu_id"] != "5005" || q["username"] != "U" {
			t.Fatalf("player_query cache hit: %v", q)
		}
		env.do(t, "POST", "admin_player_cache_delete", "", `{"qiu_id":"5005"}`, env.adminToken).
			expectOK(t, "admin_player_cache_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM player_cache WHERE qiu_id='5005'"); got != 0 {
			t.Fatalf("player_cache row survived")
		}
		env.do(t, "POST", "player_query", "", `{"query":"5005"}`, "").
			expectErr(t, "player_query", http.StatusBadRequest, 1)
	})

	t.Run("player_report", func(t *testing.T) {
		body := `{"qiu_id":"3003","username":"Reporter","avatar":"a.png","rank":9,"level":"L","max_level":"M","record":{"play_num":4},"raw":{}}`
		rec := env.doH(t, "POST", "player_report", "", body, "", map[string]string{"X-Report-Key": "0123456789abcdef"})
		var d map[string]any
		dataAs(t, "player_report", rec.expectOK(t, "player_report"), &d)
		if d["qiu_id"] != "3003" {
			t.Fatalf("player_report: %v", d)
		}
		if got := mustScalarString(t, env.db, "SELECT username FROM player_cache WHERE qiu_id='3003'"); got != "Reporter" {
			t.Fatalf("player_cache.username = %q", got)
		}
		env.doH(t, "POST", "player_report", "", body, "", map[string]string{"X-Report-Key": "wrong"}).
			expectErr(t, "player_report", http.StatusUnauthorized, 401)
	})

	t.Run("connection_pool_after_rollback", func(t *testing.T) {
		// A failed insert must not poison the pool: the next admin call works.
		env.do(t, "POST", "admin_player_cache_set", "", `{"qiu_id":""}`, env.adminToken).
			expectErr(t, "admin_player_cache_set", http.StatusBadRequest, 1)
		var d struct {
			List []map[string]any `json:"list"`
		}
		dataAs(t, "admin_lottery_prizes", env.do(t, "GET", "admin_lottery_prizes", "", "", env.adminToken).
			expectOK(t, "admin_lottery_prizes"), &d)
		if len(d.List) == 0 {
			t.Fatal("pool unusable after failed action")
		}
	})
}
