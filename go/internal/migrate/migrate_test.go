package migrate

import (
	"strings"
	"testing"
)

func TestLoadBaseline(t *testing.T) {
	migs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) != 3 {
		t.Fatalf("loaded %d migrations, want 3", len(migs))
	}
	m := migs[0]
	if m.Version != 1 || m.Name != "init" {
		t.Fatalf("migration = %04d %s", m.Version, m.Name)
	}
	if got := strings.Count(m.UpSQL, "CREATE TABLE IF NOT EXISTS"); got != 28 {
		t.Fatalf("up creates %d tables, want 28", got)
	}
	if got := strings.Count(m.DownSQL, "DROP TABLE IF EXISTS"); got != 28 {
		t.Fatalf("down drops %d tables, want 28", got)
	}
	up := Statements(m.UpSQL)
	if len(up) != 29 { // 28 CREATE + 1 seeded settings INSERT
		t.Fatalf("up statements = %d, want 29", len(up))
	}
	if !strings.Contains(SchemaMigrationsDDL, "schema_migrations") {
		t.Fatal("version table DDL missing")
	}

	align := migs[1]
	if align.Version != 2 || align.Name != "align_production" {
		t.Fatalf("migration = %04d %s", align.Version, align.Name)
	}
	if !strings.Contains(align.UpSQL, "ADD COLUMN IF NOT EXISTS") ||
		!strings.Contains(align.UpSQL, "ADD KEY IF NOT EXISTS") {
		t.Fatal("align up is not the idempotent additive form")
	}
	if !strings.Contains(align.UpSQL, "_schema_align_journal") {
		t.Fatal("align up does not journal what it adds")
	}
	if !strings.Contains(align.DownSQL, "_schema_align_0002_down") {
		t.Fatal("align down does not undo the journal")
	}
	if got := len(Statements(align.UpSQL)); got < 280 {
		t.Fatalf("align up statements = %d, want the full baseline surface", got)
	}

	comments := migs[2]
	if comments.Version != 3 || comments.Name != "app_comments" {
		t.Fatalf("migration = %04d %s", comments.Version, comments.Name)
	}
	if got := len(Statements(comments.UpSQL)); got != 1 ||
		!strings.Contains(comments.UpSQL, "CREATE TABLE IF NOT EXISTS `app_comments`") {
		t.Fatalf("0003 up must be exactly one additive CREATE TABLE, got %d statements", got)
	}
	if !strings.Contains(comments.UpSQL, "uk_app_user") {
		t.Fatal("0003 up must keep the (app_id, user_id) unique key")
	}
	if got := Statements(comments.DownSQL); len(got) != 1 || !strings.Contains(got[0], "DROP TABLE IF EXISTS `app_comments`") {
		t.Fatalf("0003 down = %#v", got)
	}
}

func TestStatementsKeepsQuotedSemicolons(t *testing.T) {
	stmts := Statements("-- note\nINSERT INTO t VALUES ('a;b');\nSELECT 1;")
	if len(stmts) != 2 {
		t.Fatalf("got %d statements: %#v", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "'a;b'") {
		t.Fatalf("quote handling broke: %q", stmts[0])
	}
}
