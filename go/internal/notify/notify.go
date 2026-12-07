// Package notify tells the WebSocket gateway that a new group message exists.
// The gateway is optional: without URL/token configured, publishing is skipped.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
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

// publishBody is the wire shape of POST /internal/publish.
type publishBody struct {
	Kind    string `json:"kind"`
	ID      int64  `json:"id"`
	GroupID int64  `json:"group_id,omitempty"`
	ConvID  int64  `json:"conv_id,omitempty"`
	UserID  int64  `json:"user_id,omitempty"`
}

func (n *Notifier) publish(ctx context.Context, kind string, msgID int64) {
	n.post(ctx, publishBody{Kind: kind, ID: msgID})
}

// RecallGroup tells the gateway that a group message was recalled; it fans the
// event out to current group members only.
func (n *Notifier) RecallGroup(ctx context.Context, msgID, groupID, userID int64) {
	n.post(ctx, publishBody{Kind: "recall", ID: msgID, GroupID: groupID, UserID: userID})
}

// RecallPM tells the gateway that a private message was recalled; both sides
// of the conversation receive the event.
func (n *Notifier) RecallPM(ctx context.Context, msgID, convID, userID int64) {
	n.post(ctx, publishBody{Kind: "recall", ID: msgID, ConvID: convID, UserID: userID})
}

func (n *Notifier) post(ctx context.Context, body publishBody) {
	if n == nil {
		return
	}
	raw, err := json.Marshal(body)
	if err != nil {
		n.warn("marshal", err)
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(raw))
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
