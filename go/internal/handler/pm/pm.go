// Package pmhandler implements the private-message domain: conversations,
// messages, send, read and recall.
package pmhandler

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/notify"
	"github.com/fengling/share-server/internal/store"
)

const defaultChatPrefix = "https://fengling.cn-nb2.rains3.com/chat/"

type api struct {
	store      store.Store
	profile    store.ProfileStore
	pm         store.PMStore
	notifier   *notify.Notifier
	chatPrefix string
}

func Register(r *httpapi.Registry, st store.Store, notifier *notify.Notifier, chatPublicURL string) {
	ps, ok := st.(store.ProfileStore)
	if !ok {
		panic("store does not implement store.ProfileStore")
	}
	pms, ok := st.(store.PMStore)
	if !ok {
		panic("store does not implement store.PMStore")
	}
	prefix := defaultChatPrefix
	if strings.TrimSpace(chatPublicURL) != "" {
		prefix = strings.TrimRight(chatPublicURL, "/") + "/chat/"
	}
	a := &api{store: st, profile: ps, pm: pms, notifier: notifier, chatPrefix: prefix}
	r.Register("pm_conversations", a.conversations)
	r.Register("pm_messages", a.messages)
	r.Register("pm_send", a.send)
	r.Register("pm_read", a.read)
	r.Register("pm_recall", a.recall)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func briefName(nickname, username string) string {
	if n := strings.TrimSpace(nickname); n != "" {
		return n
	}
	return username
}

func int64String(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func userTags(raw string) []string {
	out := []string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		t := strings.TrimSpace(part)
		if t == "" || len([]rune(t)) > 10 {
			continue
		}
		dup := false
		for _, seen := range out {
			if seen == t {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, t)
		if len(out) >= 5 {
			break
		}
	}
	return out
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func videoMeta(c *httpapi.Ctx) (w, h, d, s int64, apiErr *httpapi.APIError) {
	w = int64(c.Int("video_w", 0))
	h = int64(c.Int("video_h", 0))
	d = int64(c.Int("video_duration", 0))
	s = int64(c.Int("video_size", 0))
	if w < 0 || w > 10000 || h < 0 || h > 10000 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频尺寸参数不合法")
	}
	if d < 0 || d > 3600 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频时长参数不合法 (最长 60 分钟)")
	}
	if s < 0 || s > 2147483647 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频大小参数不合法")
	}
	return w, h, d, s, nil
}

func (a *api) videoEnabled(ctx context.Context) (bool, error) {
	raw, ok, err := a.pm.GetSetting(ctx, "video_config")
	if err != nil || !ok {
		return true, err
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return true, nil
	}
	v, ok := m["enabled"]
	if !ok {
		return true, nil
	}
	switch t := v.(type) {
	case bool:
		return t, nil
	case float64:
		return int(t) == 1, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "1", "true", "on", "yes":
			return true, nil
		}
	}
	return false, nil
}

func isNotFound(err error) bool { return errors.Is(err, store.ErrNotFound) }

func pmQuery(c *httpapi.Ctx, convID int64, limit int) store.PMMessageQuery {
	return store.PMMessageQuery{
		ConvID:   convID,
		BeforeID: int64(c.Int("before_id", 0)),
		AfterID:  int64(c.Int("after_id", 0)),
		AroundID: int64(c.Int("around_id", 0)),
		Limit:    limit,
	}
}
