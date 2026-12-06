// Package realtime owns the actions that used to stream events. SSE is gone:
// action=stream now answers 410 and points clients at the WebSocket gateway.
package realtime

import (
	"github.com/fengling/share-server/internal/httpapi"
)

// Register replaces the stream stub with the deprecation answer.
func Register(r *httpapi.Registry, wsURL string) {
	r.Register("stream", func(c *httpapi.Ctx) error {
		msg := "action=stream 已废弃, 请使用 WebSocket 实时连接"
		if wsURL != "" {
			msg = "action=stream 已废弃, 请使用 WebSocket: " + wsURL
		}
		return httpapi.NewError(410, msg)
	})
}
