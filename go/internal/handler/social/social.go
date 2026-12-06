// Package socialhandler implements the group chat domain: groups, messages,
// membership, mutes and notifications. Multipart uploads are separate.
package socialhandler

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"unicode"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/notify"
	"github.com/fengling/share-server/internal/store"
)

const defaultChatPrefix = "https://fengling.cn-nb2.rains3.com/chat/"

type api struct {
	store      store.Store
	profile    store.ProfileStore
	social     store.SocialStore
	notifier   *notify.Notifier
	chatPrefix string
}

// Register attaches this batch's 15 group actions. chatPublicURL is the
// configured S3_PUBLIC_URL; empty keeps the legacy production prefix.
func Register(r *httpapi.Registry, st store.Store, notifier *notify.Notifier, chatPublicURL string) {
	ss, ok := st.(store.SocialStore)
	if !ok {
		panic("store does not implement store.SocialStore")
	}
	ps, ok := st.(store.ProfileStore)
	if !ok {
		panic("store does not implement store.ProfileStore")
	}
	prefix := defaultChatPrefix
	if strings.TrimSpace(chatPublicURL) != "" {
		prefix = strings.TrimRight(chatPublicURL, "/") + "/chat/"
	}
	a := &api{store: st, profile: ps, social: ss, notifier: notifier, chatPrefix: prefix}
	r.Register("social_groups", a.groups)
	r.Register("social_group", a.group)
	r.Register("social_messages", a.messages)
	r.Register("social_send", a.send)
	r.Register("social_read", a.read)
	r.Register("social_recall", a.recall)
	r.Register("social_group_join", a.join)
	r.Register("social_group_leave", a.leave)
	r.Register("social_mute_set", a.muteSet)
	r.Register("social_group_notice_set", a.noticeSet)
	r.Register("social_group_allmute_set", a.allMuteSet)
	r.Register("social_group_members", a.members)
	r.Register("social_group_images", a.images)
	r.Register("admin_user_mute", a.userMute)
	r.Register("admin_user_unmute", a.userUnmute)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func displayName(id int64, nickname, username string) string {
	if n := strings.TrimSpace(nickname); n != "" {
		return n
	}
	if username != "" {
		return username
	}
	return "用户" + strconv.FormatInt(id, 10)
}

// userTags mirrors user_tags_arr(): at most 5 unique tags, each <= 10 chars.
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

func parseAtUsers(raw string) []int64 {
	if strings.TrimSpace(raw) == "" {
		return []int64{}
	}
	out := []int64{}
	for _, p := range strings.Split(raw, ",") {
		if n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func int64sCSV(ids []int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, ",")
}

// parseAtParam accepts a JSON array or a comma/space separated string.
func parseAtParam(v any, me int64) []int64 {
	var raw []int64
	switch t := v.(type) {
	case []any:
		for _, item := range t {
			raw = append(raw, anyInt64(item))
		}
	case string:
		for _, part := range strings.FieldsFunc(t, func(r rune) bool {
			return r == ',' || unicode.IsSpace(r)
		}) {
			if n, err := strconv.ParseInt(part, 10, 64); err == nil {
				raw = append(raw, n)
			}
		}
	}
	out := []int64{}
	seen := map[int64]bool{}
	for _, id := range raw {
		if id <= 0 || id == me || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func anyInt64(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	}
	return 0
}

// videoEnabled reads settings.video_config like video_config(); default on.
func (a *api) videoEnabled(ctx context.Context) (bool, error) {
	raw, ok, err := a.social.GetSetting(ctx, "video_config")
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
	return flagOn(v), nil
}

func flagOn(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return int(t) == 1
	case int:
		return t == 1
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "1", "true", "on", "yes":
			return true
		}
	}
	return false
}
