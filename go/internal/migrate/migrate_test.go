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
	if len(migs) != 1 {
		t.Fatalf("loaded %d migrations, want 1", len(migs))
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
