package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicConfigHandler(t *testing.T) {
	t.Setenv("FENGLING_PUBLIC_API_BASE", "http://example.test:9845")
	t.Setenv("FENGLING_PUBLIC_MIN_APP_VERSION", "1.2.3")
	t.Setenv("FENGLING_PUBLIC_MESSAGE", "维护公告")
	t.Setenv("FENGLING_PUBLIC_UPDATED_AT", "2026-12-07T00:00:00Z")

	rec := httptest.NewRecorder()
	publicConfigHandler(rec, httptest.NewRequest(http.MethodGet, "/config.json", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	var cfg publicConfig
	if err := json.Unmarshal(rec.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.APIBase != "http://example.test:9845" {
		t.Fatalf("api_base = %q", cfg.APIBase)
	}
	if cfg.MinAppVersion != "1.2.3" {
		t.Fatalf("min_app_version = %q", cfg.MinAppVersion)
	}
	if cfg.Message != "维护公告" {
		t.Fatalf("message = %q", cfg.Message)
	}
	if cfg.UpdatedAt != "2026-12-07T00:00:00Z" {
		t.Fatalf("updated_at = %q", cfg.UpdatedAt)
	}
}

func TestPublicConfigHandlerRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	publicConfigHandler(rec, httptest.NewRequest(http.MethodPost, "/config.json", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
