package contenthandler

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

// settingJSON loads a settings row and decodes it as a JSON object. Invalid
// JSON behaves like PHP's json_decode returning null: the caller keeps defaults.
func (a *api) settingJSON(c *httpapi.Ctx, key string) (map[string]any, bool, error) {
	raw, ok, err := a.store.GetSetting(c.R.Context(), key)
	if err != nil || !ok {
		return nil, ok, err
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		m = nil
	}
	return m, true, nil
}

func jsonString(m map[string]any, key, def string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

func jsonFloat(m map[string]any, key string, def float64) float64 {
	v, ok := m[key]
	if !ok {
		return def
	}
	switch t := v.(type) {
	case float64:
		return t
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f
		}
	}
	return def
}

func jsonInt(m map[string]any, key string, def int) int {
	v, ok := m[key]
	if !ok {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case bool:
		if t {
			return 1
		}
		return 0
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return n
		}
	}
	return def
}

// flag mirrors lottery_flag()/video_flag(): only 1/true/on/yes count as on.
func flag(v any) int {
	switch t := v.(type) {
	case bool:
		if t {
			return 1
		}
	case float64:
		if int(t) == 1 {
			return 1
		}
	case int:
		if t == 1 {
			return 1
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "1", "true", "on", "yes":
			return 1
		}
	}
	return 0
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
