package safehttp

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.9.9.9", "::1", "10.0.0.5", "172.16.3.4", "172.31.255.255",
		"192.168.1.1", "169.254.169.254", "0.0.0.0", "::", "100.64.0.1", "100.127.255.254",
		"224.0.0.1", "fe80::1", "fc00::1", "fd12::1", "::ffff:127.0.0.1",
	}
	for _, s := range blocked {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Fatalf("bad test ip %q", s)
		}
		if !BlockedIP(ip) {
			t.Errorf("%s should be blocked", s)
		}
	}
	public := []string{"8.8.8.8", "1.1.1.1", "223.5.5.5", "2606:4700:4700::1111", "100.63.255.255", "100.128.0.1"}
	for _, s := range public {
		ip := net.ParseIP(s)
		if BlockedIP(ip) {
			t.Errorf("%s should be allowed", s)
		}
	}
}

func TestCheckURL(t *testing.T) {
	for _, raw := range []string{"http://example.com/x", "https://example.com/x?y=1"} {
		if err := CheckURL(raw); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for _, raw := range []string{"file:///etc/passwd", "ftp://example.com", "gopher://x", "//example.com", "http://"} {
		if err := CheckURL(raw); err == nil {
			t.Errorf("%s should be rejected", raw)
		}
	}
}

func TestClientRefusesLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("secret"))
	}))
	defer srv.Close()

	c := New(3, 1<<20)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := c.Get(ctx, srv.URL, nil)
	if !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("want ErrBlockedAddress, got %v", err)
	}
}
