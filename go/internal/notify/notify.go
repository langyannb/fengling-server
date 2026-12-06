// Package notify tells the WebSocket gateway that a new group message exists.
// The gateway is optional: without URL/token configured, publishing is skipped.
package notify

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Notifier POSTs to the ws gateway's /internal/publish endpoint.
type Notifier struct {
	url   string
	token string
	log   *slog.Logger
	once  sync.Once
	http  *http.Client
}

// New returns nil when the feature is not configured; callers only need a nil check.
func New(url, token string, logger *slog.Logger) *Notifier {
	if url == "" || token == "" {
		return nil
	}
	return &Notifier{url: url, token: token, log: logger,
		http: &http.Client{Timeout: 5 * time.Second}}
}

// Group publishes one group message id. Failures are logged, never returned.
func (n *Notifier) Group(ctx context.Context, msgID int64) {
	n.publish(ctx, "group", msgID)
}

// PM publishes one private message id (kind "pm").
func (n *Notifier) PM(ctx context.Context, msgID int64) {
	n.publish(ctx, "pm", msgID)
}

func (n *Notifier) publish(ctx context.Context, kind string, msgID int64) {
	if n == nil {
		return
	}
	body := []byte(fmt.Sprintf(`{"kind":"%s","id":%d}`, kind, msgID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		n.warn("build request", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Notify-Token", n.token)
	resp, err := n.http.Do(req)
	if err != nil {
		n.warn("publish", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		n.warn("publish status", fmt.Errorf("HTTP %d", resp.StatusCode))
	}
}

func (n *Notifier) warn(what string, err error) {
	if n.log != nil {
		n.log.Warn("ws publish failed", "what", what, "error", err)
	}
}
