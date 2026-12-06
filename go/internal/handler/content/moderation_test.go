package contenthandler_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/fengling/share-server/internal/store"
)

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestModerationAuthMatrix(t *testing.T) {
	srv, st, _ := setup(t)
	normal := seedUser(t, st, "user", "user")
	admin := seedUser(t, st, "root", "admin")
	for _, action := range []string{"crash_reports", "harm_reports", "harm_report_delete", "harm_report_status"} {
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

func TestCrashReportsList(t *testing.T) {
	srv, st, _ := setup(t)
	admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()

	if err := st.InsertCrashReport(ctx, store.CrashReport{
		Device: "Pixel", AndroidVersion: "14", AppVersion: "2.0", Stack: "boom", IP: "1.1.1.1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertCrashReport(ctx, store.CrashReport{
		Device: "Mi", AndroidVersion: "13", AppVersion: "2.1", Stack: "bang", IP: "2.2.2.2",
	}); err != nil {
		t.Fatal(err)
	}

	e := expectOK(t, get(srv, "crash_reports", "", bearer(admin)))
	var rows []struct {
		ID             int64  `json:"id"`
		Device         string `json:"device"`
		AndroidVersion string `json:"android_version"`
		AppVersion     string `json:"app_version"`
		Stack          string `json:"stack"`
		IP             string `json:"ip"`
		CreatedAt      string `json:"created_at"`
	}
	if err := json.Unmarshal(e.Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows: %d", len(rows))
	}
	if rows[0].Device != "Mi" || rows[0].CreatedAt == "" || rows[0].ID == 0 {
		t.Fatalf("newest first: %+v", rows[0])
	}
}

func TestHarmReportsFlow(t *testing.T) {
	srv, st, _ := setup(t)
	admin := seedUser(t, st, "root", "admin")
	ctx := t.Context()

	if err := st.InsertHarmReport(ctx, store.HarmReport{
		AppID: 1, AppName: "A", Content: "bad", Contact: "qq", IP: "1.1.1.1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertHarmReport(ctx, store.HarmReport{
		AppID: 2, AppName: "B", Content: "worse", IP: "2.2.2.2",
	}); err != nil {
		t.Fatal(err)
	}

	e := expectOK(t, get(srv, "harm_reports", "", bearer(admin)))
	var rows []struct {
		ID        int64  `json:"id"`
		AppID     int64  `json:"app_id"`
		AppName   string `json:"app_name"`
		Content   string `json:"content"`
		Status    int64  `json:"status"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(e.Data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != 2 || rows[1].ID != 1 {
		t.Fatalf("list: %+v", rows)
	}
	target := rows[0].ID

	expectErr(t, post(srv, "harm_report_status", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectOK(t, post(srv, "harm_report_status", `{"id":`+itoa(target)+`,"status":1}`, bearer(admin)))
	e = expectOK(t, get(srv, "harm_reports", "", bearer(admin)))
	_ = json.Unmarshal(e.Data, &rows)
	var updated bool
	for _, r := range rows {
		if r.ID == target && r.Status == 1 && r.CreatedAt != "" {
			updated = true
		}
	}
	if !updated {
		t.Fatalf("status update: %+v", rows)
	}

	expectErr(t, post(srv, "harm_report_delete", `{}`, bearer(admin)),
		http.StatusBadRequest, 1, "参数错误")
	expectOK(t, post(srv, "harm_report_delete", `{"id":`+itoa(target)+`}`, bearer(admin)))
	e = expectOK(t, get(srv, "harm_reports", "", bearer(admin)))
	_ = json.Unmarshal(e.Data, &rows)
	if len(rows) != 1 {
		t.Fatalf("delete: %+v", rows)
	}
}
