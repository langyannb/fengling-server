package httpapi_test

// Content reads and writes against the real MySQL store. The store layer was
// already covered by B4a; this file covers the handoff: handler -> store ->
// JSON response, including []byte/NULL/time-column scanning.

import (
	"net/http"
	"testing"
)

func TestLiveContentRead(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("categories", func(t *testing.T) {
		var rows []map[string]any
		dataAs(t, "categories", env.do(t, "GET", "categories", "", "", "").expectOK(t, "categories"), &rows)
		if len(rows) != 3 {
			t.Fatalf("categories: %v", rows)
		}
		byID := map[float64]map[string]any{}
		for _, r := range rows {
			byID[r["id"].(float64)] = r
		}
		if byID[2]["parent_id"].(float64) != 1 || byID[1]["name"] != "top" {
			t.Fatalf("categories: %v", rows)
		}
	})

	t.Run("apps", func(t *testing.T) {
		var rows []map[string]any
		dataAs(t, "apps", env.do(t, "GET", "apps", "", "", "").expectOK(t, "apps"), &rows)
		if len(rows) != 4 { // active only: 1,2,3,5
			t.Fatalf("apps count = %d: %v", len(rows), rows)
		}
		if _, leaked := rows[0]["contributor_qq"]; leaked {
			t.Fatalf("public apps leaked contributor_qq: %v", rows[0])
		}
		dataAs(t, "apps", env.do(t, "GET", "apps", "category_id=2", "", "").expectOK(t, "apps filter"), &rows)
		if len(rows) != 1 {
			t.Fatalf("category filter: %v", rows)
		}
		dataAs(t, "apps", env.do(t, "GET", "apps", "include_inactive=1", "", env.adminToken).expectOK(t, "apps admin"), &rows)
		if len(rows) != 5 {
			t.Fatalf("admin include_inactive: %d", len(rows))
		}
	})

	t.Run("app_detail", func(t *testing.T) {
		var d map[string]any
		dataAs(t, "app_detail", env.do(t, "GET", "app_detail", "id=1", "", "").expectOK(t, "app_detail"), &d)
		if d["name"] != "AppOne" || d["version"] != "1.0" {
			t.Fatalf("app_detail: %v", d)
		}
		links, ok := d["pan_links"].([]any)
		if !ok || len(links) != 2 {
			t.Fatalf("pan_links: %v", d["pan_links"])
		}
		if _, leaked := d["contributor_qq"]; leaked {
			t.Fatalf("public app_detail leaked contributor_qq: %v", d)
		}
		env.do(t, "GET", "app_detail", "id=9999", "", "").expectErr(t, "app_detail", http.StatusBadRequest, 1)
	})

	t.Run("banners", func(t *testing.T) {
		var rows []map[string]any
		dataAs(t, "banners", env.do(t, "GET", "banners", "", "", "").expectOK(t, "banners"), &rows)
		if len(rows) != 1 || rows[0]["id"].(float64) != 1 || rows[0]["app_name"] != "AppOne" {
			t.Fatalf("banners: %v", rows)
		}
	})

	t.Run("contributors", func(t *testing.T) {
		var rows []map[string]any
		dataAs(t, "contributors", env.do(t, "GET", "contributors", "", "", "").expectOK(t, "contributors"), &rows)
		if len(rows) != 1 || rows[0]["name"] != "C" {
			t.Fatalf("contributors: %v", rows)
		}
		if _, leaked := rows[0]["qq"]; leaked {
			t.Fatalf("public contributors leaked qq: %v", rows[0])
		}
		dataAs(t, "contributor_apps", env.do(t, "GET", "contributor_apps", "", "", env.adminToken).
			expectOK(t, "contributor_apps"), &rows)
		if len(rows) != 1 || rows[0]["qq"] != "1001" {
			t.Fatalf("contributor_apps: %v", rows)
		}
	})

	t.Run("crash_report", func(t *testing.T) {
		env.do(t, "POST", "crash_report", "", `{"stack":"boom at x","device":"d3"}`, "").expectOK(t, "crash_report")
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM crash_reports WHERE stack='boom at x'"); n != 1 {
			t.Fatalf("crash_reports rows = %d", n)
		}
	})

	t.Run("harm_report", func(t *testing.T) {
		env.do(t, "POST", "harm_report", "", `{"content":"被和谐了","app_id":1}`, "").expectOK(t, "harm_report")
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM harm_reports WHERE content='被和谐了' AND app_id=1"); n != 1 {
			t.Fatalf("harm_reports rows = %d", n)
		}
	})

	t.Run("link_click", func(t *testing.T) {
		var d map[string]any
		dataAs(t, "link_click", env.do(t, "POST", "link_click", "", `{"id":2}`, "").expectOK(t, "link_click"), &d)
		if d["url"] != "u2" {
			t.Fatalf("link_click: %v", d)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM clicks WHERE link_id = 2"); n != 2 {
			t.Fatalf("clicks for link 2 = %d", n)
		}
	})

	t.Run("settings_and_version", func(t *testing.T) {
		var about map[string]any
		dataAs(t, "about_config_get", env.do(t, "GET", "about_config_get", "", "", "").expectOK(t, "about_config_get"), &about)
		if about["banner_text"] == "" || about["banner_sub"] == "" {
			t.Fatalf("about defaults: %v", about)
		}
		var notice map[string]any
		dataAs(t, "notice_get", env.do(t, "GET", "notice_get", "", "", "").expectOK(t, "notice_get"), &notice)
		if notice["mode"] != "daily" || notice["enabled"].(float64) != 0 {
			t.Fatalf("notice defaults: %v", notice)
		}
		var ver map[string]any
		dataAs(t, "version", env.do(t, "GET", "version", "", "", "").expectOK(t, "version"), &ver)
		if ver["version"] != "1.0.0" || ver["update_mode"] != "internal" {
			t.Fatalf("version defaults: %v", ver)
		}
		var video map[string]any
		dataAs(t, "video_config", env.do(t, "GET", "video_config", "", "", "").expectOK(t, "video_config"), &video)
		if video["max_mb"].(float64) <= 0 {
			t.Fatalf("video config: %v", video)
		}
	})

	t.Run("admin_lists", func(t *testing.T) {
		var rows []map[string]any
		dataAs(t, "crash_reports", env.do(t, "GET", "crash_reports", "", "", env.adminToken).
			expectOK(t, "crash_reports"), &rows)
		if len(rows) < 2 {
			t.Fatalf("crash_reports: %v", rows)
		}
		var harm []map[string]any
		dataAs(t, "harm_reports", env.do(t, "GET", "harm_reports", "", "", env.adminToken).
			expectOK(t, "harm_reports"), &harm)
		if len(harm) < 2 || harm[0]["created_at"] == "" {
			t.Fatalf("harm_reports shape: %v", harm)
		}
		var st map[string]any
		dataAs(t, "stats", env.do(t, "GET", "stats", "", "", env.adminToken).expectOK(t, "stats"), &st)
		if st["total_apps"].(float64) != 5 || st["total_clicks"].(float64) < 3 {
			t.Fatalf("stats: %v", st)
		}
	})

	t.Run("moderation_writes", func(t *testing.T) {
		var d map[string]any
		dataAs(t, "harm_report_status", env.do(t, "POST", "harm_report_status", "", `{"id":1,"status":1}`, env.adminToken).
			expectOK(t, "harm_report_status"), &d)
		if got := mustScalarInt(t, env.db, "SELECT status FROM harm_reports WHERE id=1"); got != 1 {
			t.Fatalf("harm_reports.status = %d", got)
		}
		env.do(t, "POST", "harm_report_delete", "", `{"id":2}`, env.adminToken).expectOK(t, "harm_report_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM harm_reports WHERE id=2"); got != 0 {
			t.Fatalf("harm report 2 survived delete")
		}
	})
}

func TestLiveContentWrite(t *testing.T) {
	env := openLiveEnv(t)
	mustExec(t, env.db, "UPDATE users SET password='x' WHERE id=4") // keep the admin fixture independent

	t.Run("category", func(t *testing.T) {
		var created struct{ ID int64 }
		dataAs(t, "category_create", env.do(t, "POST", "category_create", "",
			`{"name":"LiveCat","parent_id":1,"color":"#222"}`, env.adminToken).expectOK(t, "category_create"), &created)
		if created.ID == 0 {
			t.Fatal("category_create id 0")
		}
		env.do(t, "POST", "category_update", "", `{"id":`+itoa(created.ID)+`,"name":"LiveCat2"}`, env.adminToken).
			expectOK(t, "category_update")
		if got := mustScalarString(t, env.db, "SELECT name FROM categories WHERE id=?", created.ID); got != "LiveCat2" {
			t.Fatalf("categories.name = %q", got)
		}
		env.do(t, "POST", "category_delete", "", `{"id":`+itoa(created.ID)+`}`, env.adminToken).expectOK(t, "category_delete")
		// Error 1062 must surface as a business message, not a 500.
		env.do(t, "POST", "category_create", "", `{"name":"top"}`, env.adminToken).
			expectErr(t, "category_create duplicate", http.StatusBadRequest, 1)
	})

	t.Run("app", func(t *testing.T) {
		var created struct{ ID int64 }
		dataAs(t, "app_create", env.do(t, "POST", "app_create", "",
			`{"name":"LiveApp","category_id":1,"screenshots":"[\"https://img/1\"]","new_flag":1,"release_date":"2026-12-01"}`,
			env.adminToken).expectOK(t, "app_create"), &created)
		if created.ID == 0 {
			t.Fatal("app_create id 0")
		}
		env.do(t, "POST", "app_update", "", `{"id":`+itoa(created.ID)+`,"name":"LiveApp2","rating":4.5}`, env.adminToken).
			expectOK(t, "app_update")
		var detail map[string]any
		dataAs(t, "app_detail", env.do(t, "GET", "app_detail", "id="+itoa(created.ID), "", "").expectOK(t, "app_detail"), &detail)
		if detail["name"] != "LiveApp2" || detail["rating"].(float64) != 4.5 {
			t.Fatalf("created app: %v", detail)
		}
		env.do(t, "POST", "app_delete", "", `{"id":`+itoa(created.ID)+`}`, env.adminToken).expectOK(t, "app_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM apps WHERE id=?", created.ID); got != 0 {
			t.Fatalf("app survived delete")
		}
	})

	t.Run("link", func(t *testing.T) {
		var created struct{ ID int64 }
		dataAs(t, "link_create", env.do(t, "POST", "link_create", "",
			`{"app_id":1,"url":"https://pan.example/x","pan_type":"quark","label":"Q","password":"abcd"}`,
			env.adminToken).expectOK(t, "link_create"), &created)
		if created.ID == 0 {
			t.Fatal("link_create id 0")
		}
		env.do(t, "POST", "link_update", "", `{"id":`+itoa(created.ID)+`,"label":"New"}`, env.adminToken).
			expectOK(t, "link_update")
		if got := mustScalarString(t, env.db, "SELECT label FROM pan_links WHERE id=?", created.ID); got != "New" {
			t.Fatalf("pan_links.label = %q", got)
		}
		env.do(t, "POST", "link_delete", "", `{"id":`+itoa(created.ID)+`}`, env.adminToken).expectOK(t, "link_delete")
	})

	t.Run("banner", func(t *testing.T) {
		var created struct{ ID int64 }
		dataAs(t, "banner_create", env.do(t, "POST", "banner_create", "",
			`{"image":"https://img/b","title":"T","app_id":1,"url":"https://x","sort_order":2}`,
			env.adminToken).expectOK(t, "banner_create"), &created)
		if created.ID == 0 {
			t.Fatal("banner_create id 0")
		}
		env.do(t, "POST", "banner_update", "", `{"id":`+itoa(created.ID)+`,"title":"New"}`, env.adminToken).
			expectOK(t, "banner_update")
		if got := mustScalarString(t, env.db, "SELECT title FROM banners WHERE id=?", created.ID); got != "New" {
			t.Fatalf("banners.title = %q", got)
		}
		env.do(t, "POST", "banner_delete", "", `{"id":`+itoa(created.ID)+`}`, env.adminToken).expectOK(t, "banner_delete")
	})

	t.Run("settings", func(t *testing.T) {
		env.do(t, "POST", "version_update", "",
			`{"version":"2.0.0","url":"https://apk/x","update_log":"log","update_mode":"external","force_update":1,"size_mb":12.5,"release_date":"2026-12-01"}`,
			env.adminToken).expectOK(t, "version_update")
		var ver map[string]any
		dataAs(t, "version", env.do(t, "GET", "version", "", "", "").expectOK(t, "version"), &ver)
		if ver["version"] != "2.0.0" || ver["release_date"] != "2026-12-01" {
			t.Fatalf("version after write: %v", ver)
		}
		env.do(t, "POST", "about_config_set", "", `{"qq_group":"123","website":"https://w"}`, env.adminToken).
			expectOK(t, "about_config_set")
		var about map[string]any
		dataAs(t, "about_config_get", env.do(t, "GET", "about_config_get", "", "", "").expectOK(t, "about_config_get"), &about)
		if about["qq_group"] != "123" {
			t.Fatalf("about after write: %v", about)
		}
		env.do(t, "POST", "notice_set", "", `{"content":"hello","mode":"every","enabled":1}`, env.adminToken).
			expectOK(t, "notice_set")
		var notice map[string]any
		dataAs(t, "notice_get", env.do(t, "GET", "notice_get", "", "", "").expectOK(t, "notice_get"), &notice)
		if notice["content"] != "hello" || notice["enabled"].(float64) != 1 {
			t.Fatalf("notice after write: %v", notice)
		}
	})

	t.Run("contributor", func(t *testing.T) {
		var created struct{ ID int64 }
		dataAs(t, "contributor_create", env.do(t, "POST", "contributor_create", "",
			`{"qq":"123456","name":"N","bio":"B"}`, env.adminToken).expectOK(t, "contributor_create"), &created)
		if created.ID == 0 {
			t.Fatal("contributor_create id 0")
		}
		env.do(t, "POST", "contributor_update", "", `{"id":`+itoa(created.ID)+`,"name":"New"}`, env.adminToken).
			expectOK(t, "contributor_update")
		if got := mustScalarString(t, env.db, "SELECT name FROM contributors WHERE id=?", created.ID); got != "New" {
			t.Fatalf("contributors.name = %q", got)
		}
		env.do(t, "POST", "contributor_delete", "", `{"id":`+itoa(created.ID)+`}`, env.adminToken).
			expectOK(t, "contributor_delete")
		env.do(t, "POST", "contributor_create", "", `{"qq":"1001","name":"dup"}`, env.adminToken).
			expectErr(t, "contributor_create duplicate qq", http.StatusBadRequest, 1)
	})
}
