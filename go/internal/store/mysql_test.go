package store

import (
	"strings"
	"testing"
)

// TestOpenMySQLRejectsParseTime needs no server: the DSN is rejected before
// sql.Open. parseTime=true would make DATETIME columns return RFC3339 and
// change every timestamp in the API response.
func TestOpenMySQLRejectsParseTime(t *testing.T) {
	_, err := OpenMySQL("u:p@tcp(127.0.0.1:1)/db?parseTime=true")
	if err == nil || !strings.Contains(err.Error(), "parseTime") {
		t.Fatalf("OpenMySQL err = %v, want parseTime rejection", err)
	}
}
