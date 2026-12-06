// Package playerhandler implements the 球球号 (player) domain: anonymous query,
// client report, and the admin cache / upstream / report-key actions.
package playerhandler

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/safehttp"
	"github.com/fengling/share-server/internal/store"
)

type settingsStore interface {
	GetSetting(ctx context.Context, key string) (string, bool, error)
	SetSettingValue(ctx context.Context, key, value string) error
}

// httpClient is safehttp.Client in production and a plain local server in
// tests. Keeping it an interface lets the SSRF guard stay in safehttp.
type httpClient interface {
	Do(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error)
}

type api struct {
	store    store.PlayerStore
	settings settingsStore
	client   httpClient
	limiter  *reportLimiter
	now      func() time.Time
}

// Register attaches the player actions.
func Register(r *httpapi.Registry, st store.Store) {
	ps, ok := st.(store.PlayerStore)
	if !ok {
		panic("store does not implement store.PlayerStore")
	}
	ss, ok := st.(settingsStore)
	if !ok {
		panic("store does not implement settingsStore")
	}
	a := &api{
		store:    ps,
		settings: ss,
		client:   safehttp.New(3, 1<<20),
		limiter:  newReportLimiter(60, time.Minute),
		now:      time.Now,
	}
	a.register(r)
}

func (a *api) register(r *httpapi.Registry) {
	r.Register("player_query", a.query)
	r.Register("player_report", a.report)
	r.Register("admin_player_api_get", a.apiGet)
	r.Register("admin_player_api_set", a.apiSet)
	r.Register("admin_player_cache_set", a.cacheSet)
	r.Register("admin_player_cache_delete", a.cacheDelete)
	r.Register("admin_player_report_key_get", a.reportKeyGet)
	r.Register("admin_player_report_key_set", a.reportKeySet)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("player error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func settingValue(ctx context.Context, s settingsStore, key string) (string, error) {
	v, _, err := s.GetSetting(ctx, key)
	return v, err
}

// profile is player_cache_out().
type profile struct {
	QiuID     string `json:"qiu_id"`
	UID       string `json:"uid"`
	Username  string `json:"username"`
	Avatar    string `json:"avatar"`
	Rank      int64  `json:"rank"`
	Level     string `json:"level"`
	MaxLevel  string `json:"max_level"`
	Record    any    `json:"record"`
	UpdatedAt string `json:"updated_at"`
}

func cacheProfile(p *store.PlayerCache) profile {
	var record any = []any{}
	if strings.TrimSpace(p.RecordJSON) != "" {
		if json.Unmarshal([]byte(p.RecordJSON), &record) != nil {
			record = []any{}
		}
	}
	return profile{
		QiuID: p.QiuID, UID: p.RankText, Username: p.Username, Avatar: p.Avatar,
		Rank: p.Rank, Level: p.Level, MaxLevel: p.MaxLevel, Record: record,
		UpdatedAt: p.UpdatedAt,
	}
}

// normalized is player_normalize()'s output.
type normalized struct {
	QiuID, Username, Avatar, RankText, Level, MaxLevel string
	Rank                                               int64
	Record, Raw                                        any
}

func clipRunes(v any, n int) string {
	s, ok := v.(string)
	if !ok {
		if v == nil {
			return ""
		}
		switch t := v.(type) {
		case float64:
			s = strconv.FormatFloat(t, 'f', -1, 64)
		case bool:
			if t {
				s = "1"
			} else {
				s = "0"
			}
		default:
			return ""
		}
	}
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func first(in map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := in[k]; ok {
			return v
		}
	}
	return nil
}

func playerNormalize(in map[string]any) *normalized {
	qiu := strings.TrimSpace(scalarString(first(in, "qiu_id", "uid", "id", "player_id")))
	if qiu == "" {
		return nil
	}
	rank := int64(0)
	switch v := first(in, "rank", "rank_no", "ranking").(type) {
	case float64:
		rank = int64(v)
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			rank = int64(f)
		}
	}
	record := first(in, "record", "records", "zhanji")
	if record == nil {
		record = []any{}
	}
	if _, ok := record.(map[string]any); !ok {
		if _, ok := record.([]any); !ok {
			record = []any{}
		}
	}
	return &normalized{
		QiuID:    clipRunes(qiu, 40),
		Username: clipRunes(first(in, "username", "nickname", "name"), 80),
		Avatar:   clipRunes(first(in, "avatar", "head", "head_url", "avatar_url"), 255),
		Rank:     rank,
		RankText: clipRunes(first(in, "uid", "rank_text"), 60),
		Level:    clipRunes(first(in, "level", "duanwei"), 60),
		MaxLevel: clipRunes(first(in, "max_level", "max_duanwei"), 60),
		Record:   record,
		Raw:      in,
	}
}

func (a *api) toStore(p *normalized) store.PlayerCache {
	record, _ := json.Marshal(p.Record)
	raw, _ := json.Marshal(p.Raw)
	return store.PlayerCache{
		QiuID: p.QiuID, Username: p.Username, Avatar: p.Avatar, Rank: p.Rank,
		RankText: p.RankText, Level: p.Level, MaxLevel: p.MaxLevel,
		RecordJSON: string(record), RawJSON: string(raw),
	}
}

func (a *api) query(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	query := strings.TrimSpace(c.String("query", ""))
	if query == "" {
		return httpapi.BadRequest("请输入球球号或用户名")
	}
	if utf8.RuneCountInString(query) > 40 {
		return httpapi.BadRequest("查询内容过长")
	}
	maxAge := c.Int("max_age", 600)
	if maxAge < 60 {
		maxAge = 60
	}
	if maxAge > 86400 {
		maxAge = 86400
	}

	row, err := a.store.FindPlayerCache(ctx, query)
	if err != nil && err != store.ErrNotFound {
		return internal(c, err)
	}
	if row != nil && a.now().Unix()-row.UpdatedUnix <= int64(maxAge) {
		c.OKCached(cacheProfile(row), "ok", 60)
		return nil
	}

	fresh, ferr := a.fetchUpstream(ctx, query)
	if ferr != nil {
		c.Log.Warn("player upstream failed", "request_id", c.RequestID, "error", ferr)
	}
	if fresh == nil {
		if row != nil {
			c.OKCached(cacheProfile(row), "cached", 60)
			return nil
		}
		return httpapi.BadRequest("还没有这个账号的数据，等游戏内上报后再查")
	}
	if err := a.store.UpsertPlayerCache(ctx, a.toStore(fresh)); err != nil {
		return internal(c, err)
	}
	saved, err := a.store.GetPlayerCache(ctx, fresh.QiuID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(cacheProfile(saved))
	return nil
}

type upstreamConfig struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// fetchUpstream calls the admin-configured URL; nil means "no upstream or it
// failed", which the caller turns into a cached answer or a 400.
func (a *api) fetchUpstream(ctx context.Context, query string) (*normalized, error) {
	raw, err := settingValue(ctx, a.settings, "player_api")
	if err != nil || strings.TrimSpace(raw) == "" {
		return nil, err
	}
	var cfg upstreamConfig
	if json.Unmarshal([]byte(raw), &cfg) != nil {
		return nil, nil
	}
	target := strings.TrimSpace(cfg.URL)
	if target == "" {
		return nil, nil
	}
	target = strings.ReplaceAll(target, "{query}", url.QueryEscape(query))
	headers := map[string]string{
		"User-Agent": "FenglingShare/1.0",
		"Accept":     "application/json",
	}
	for k, v := range cfg.Headers {
		headers[k] = v
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	resp, err := a.client.Do(reqCtx, http.MethodGet, target, headers, nil)
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status >= 300 {
		return nil, fmt.Errorf("upstream HTTP %d", resp.Status)
	}
	var obj map[string]any
	if json.Unmarshal(resp.Body, &obj) != nil {
		return nil, fmt.Errorf("upstream body is not a JSON object")
	}
	return playerNormalize(obj), nil
}

func (a *api) report(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	key, err := settingValue(ctx, a.settings, "player_report_key")
	if err != nil {
		return internal(c, err)
	}
	given := c.R.Header.Get("X-Report-Key")
	if given == "" {
		given = c.String("key", "")
	}
	if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(given)) != 1 {
		return httpapi.NewError(401, "上报密钥不正确")
	}
	if !a.limiter.allow(c.IP, a.now()) {
		return httpapi.NewError(429, "上报太频繁，请稍后再试")
	}
	in := c.Params.Object()
	p := playerNormalize(in)
	if p == nil {
		return httpapi.BadRequest("缺少球号")
	}
	if err := a.store.UpsertPlayerCache(ctx, a.toStore(p)); err != nil {
		return internal(c, err)
	}
	saved, err := a.store.GetPlayerCache(ctx, p.QiuID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(cacheProfile(saved))
	return nil
}

func (a *api) apiGet(c *httpapi.Ctx) error {
	raw, err := settingValue(c.R.Context(), a.settings, "player_api")
	if err != nil {
		return internal(c, err)
	}
	cfg := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	c.OK(map[string]any{"config": cfg})
	return nil
}

func (a *api) apiSet(c *httpapi.Ctx) error {
	rawURL := strings.TrimSpace(c.String("url", ""))
	headers := map[string]string{}
	if obj, ok := c.Params.Get("headers"); ok {
		if m, ok := obj.(map[string]any); ok {
			for k, v := range m {
				headers[k] = scalarString(v)
			}
		}
	}
	if rawURL != "" {
		lower := strings.ToLower(rawURL)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			return httpapi.BadRequest("URL 必须以 http(s):// 开头")
		}
		if err := a.checkUpstreamURL(rawURL); err != nil {
			return httpapi.BadRequest("URL 指向内网地址, 已拒绝")
		}
	}
	cfg := upstreamConfig{URL: rawURL, Headers: headers}
	blob, _ := json.Marshal(cfg)
	if err := a.settings.SetSettingValue(c.R.Context(), "player_api", string(blob)); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"config": cfg})
	return nil
}

// checkUpstreamURL rejects a host that is, or resolves only to, a blocked IP.
// The request-time dialer check remains the authority (DNS can change).
func (a *api) checkUpstreamURL(raw string) error {
	candidate := strings.ReplaceAll(raw, "{query}", "probe")
	u, err := url.Parse(candidate)
	if err != nil {
		return err
	}
	if err := safehttp.CheckURL(candidate); err != nil {
		return err
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		if safehttp.BlockedIP(ip) {
			return safehttp.ErrBlockedAddress
		}
		return nil
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		// Unresolvable now; the dialer still refuses a blocked address later.
		return nil
	}
	for _, ip := range ips {
		if !safehttp.BlockedIP(ip) {
			return nil
		}
	}
	return safehttp.ErrBlockedAddress
}

func scalarString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case nil:
		return ""
	}
	blob, _ := json.Marshal(v)
	return string(blob)
}

func (a *api) cacheSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	qiu := strings.TrimSpace(c.String("qiu_id", ""))
	if qiu == "" {
		return httpapi.BadRequest("缺少 qiu_id")
	}
	record := any([]any{})
	if v, ok := c.Params.Get("record"); ok && v != nil {
		switch v.(type) {
		case map[string]any, []any:
			record = v
		}
	}
	rank := c.Int64("rank", 0)
	p := store.PlayerCache{
		QiuID:    clipRunes(qiu, 40),
		Username: clipRunes(strings.TrimSpace(c.String("username", "")), 80),
		Avatar:   clipRunes(strings.TrimSpace(c.String("avatar", "")), 255),
		Rank:     rank,
		RankText: clipRunes(strings.TrimSpace(c.String("rank_text", "")), 60),
		Level:    clipRunes(strings.TrimSpace(c.String("level", "")), 60),
		MaxLevel: clipRunes(strings.TrimSpace(c.String("max_level", "")), 60),
	}
	blob, _ := json.Marshal(record)
	p.RecordJSON = string(blob)
	p.RawJSON = "{}"
	if err := a.store.UpsertPlayerCache(ctx, p); err != nil {
		return internal(c, err)
	}
	saved, err := a.store.GetPlayerCache(ctx, p.QiuID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(cacheProfile(saved))
	return nil
}

func (a *api) cacheDelete(c *httpapi.Ctx) error {
	qiu := strings.TrimSpace(c.String("qiu_id", ""))
	if qiu == "" {
		return httpapi.BadRequest("缺少 qiu_id")
	}
	if err := a.store.DeletePlayerCache(c.R.Context(), qiu); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"deleted": 1})
	return nil
}

// maskSecret keeps the last four characters so an admin can tell two keys
// apart without the response ever carrying a usable secret.
func maskSecret(key string) string {
	if key == "" {
		return ""
	}
	r := []rune(key)
	if len(r) <= 4 {
		return strings.Repeat("*", len(r))
	}
	return "********" + string(r[len(r)-4:])
}

func (a *api) reportKeyGet(c *httpapi.Ctx) error {
	key, err := settingValue(c.R.Context(), a.settings, "player_report_key")
	if err != nil {
		return internal(c, err)
	}
	if key == "" {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return internal(c, err)
		}
		key = hex.EncodeToString(b)
		if err := a.settings.SetSettingValue(c.R.Context(), "player_report_key", key); err != nil {
			return internal(c, err)
		}
	}
	c.OK(map[string]any{"key": maskSecret(key), "key_set": true})
	return nil
}

func (a *api) reportKeySet(c *httpapi.Ctx) error {
	key := strings.TrimSpace(c.String("key", ""))
	if len(key) < 16 {
		return httpapi.BadRequest("密钥至少 16 位")
	}
	if err := a.settings.SetSettingValue(c.R.Context(), "player_report_key", key); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"key": maskSecret(key), "key_set": true})
	return nil
}

// reportLimiter is a per-IP fixed window; player_report is anonymous, so the
// global limiter alone is too coarse for a gaming client that retries.
type reportLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]reportBucket
}

type reportBucket struct {
	start time.Time
	count int
}

func newReportLimiter(limit int, window time.Duration) *reportLimiter {
	return &reportLimiter{limit: limit, window: window, buckets: map[string]reportBucket{}}
}

func (l *reportLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buckets) > 4096 {
		for k, b := range l.buckets {
			if now.Sub(b.start) > 2*l.window {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[ip]
	if !ok || now.Sub(b.start) >= l.window {
		l.buckets[ip] = reportBucket{start: now, count: 1}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	l.buckets[ip] = b
	return true
}
