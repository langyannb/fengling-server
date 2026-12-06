// Package uchandler implements the UC 网盘 actions: QR login, manual cookie,
// share resolve and import. Credentials live in settings (key uc_auth), never
// in a response and never on disk; the PHP version wrote a uc_auth.php file.
package uchandler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/safehttp"
	"github.com/fengling/share-server/internal/store"
)

const (
	defaultAPIBase = "https://pc-api.uc.cn/1/clouddrive"
	defaultCASBase = "https://api.open.uc.cn/cas/ajax"
	defaultWebBase = "https://drive.uc.cn"
	ucUserAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
	ucClientID     = "381"
	authSettingKey = "uc_auth"
)

type settingsStore interface {
	GetSetting(ctx context.Context, key string) (string, bool, error)
	SetSettingValue(ctx context.Context, key, value string) error
}

type httpClient interface {
	Do(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error)
}

// noRedirectClient walks redirects manually (UC login cookie collection).
type noRedirectClient interface {
	DoNoRedirect(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error)
}

// uploadFunc is s3.Client.Put in production; tests inject a recorder.
type uploadFunc func(ctx context.Context, key string, data []byte, contentType string) (string, error)

type Drive struct {
	APIBase    string
	CASBase    string
	WebBase    string
	Client     httpClient
	NoRedirect noRedirectClient
	settings   settingsStore
	upload     uploadFunc
}

type api struct {
	drive *Drive
}

// Register attaches the UC actions. All of them are admin-only in PHP
// (require_admin), so actions.go marks them Admin too.
func Register(r *httpapi.Registry, st store.Store, client *s3.Client) {
	ss, ok := st.(settingsStore)
	if !ok {
		panic("store does not implement settingsStore")
	}
	sc := safehttp.New(5, 320<<20)
	d := &Drive{
		APIBase:    defaultAPIBase,
		CASBase:    defaultCASBase,
		WebBase:    defaultWebBase,
		Client:     sc,
		NoRedirect: sc,
		settings:   ss,
	}
	if client != nil {
		d.upload = client.Put
	}
	a := &api{drive: d}
	a.register(r)
}

func (a *api) register(r *httpapi.Registry) {
	r.Register("uc_status", a.status)
	r.Register("uc_qr_create", a.qrCreate)
	r.Register("uc_qr_poll", a.qrPoll)
	r.Register("uc_cookie_set", a.cookieSet)
	r.Register("uc_logout", a.logout)
	r.Register("uc_resolve", a.resolve)
	r.Register("uc_import", a.importFiles)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("uc error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

// auth is the uc_auth.php array, stored as JSON in settings.
type auth struct {
	Cookie   string `json:"cookie"`
	TS       int64  `json:"ts"`
	Nickname string `json:"nickname"`
	Account  string `json:"account"`
	Source   string `json:"source,omitempty"`
}

func (d *Drive) loadAuth(ctx context.Context) (auth, error) {
	raw, _, err := d.settings.GetSetting(ctx, authSettingKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return auth{}, err
	}
	var a auth
	if json.Unmarshal([]byte(raw), &a) != nil {
		return auth{}, nil
	}
	return a, nil
}

func (d *Drive) saveAuth(ctx context.Context, a auth) error {
	blob, _ := json.Marshal(a)
	return d.settings.SetSettingValue(ctx, authSettingKey, string(blob))
}

func (d *Drive) clearAuth(ctx context.Context) error {
	return d.settings.SetSettingValue(ctx, authSettingKey, "")
}

func (a *api) status(c *httpapi.Ctx) error {
	au, err := a.drive.loadAuth(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	if au.Cookie == "" {
		c.OK(map[string]any{"logged_in": false})
		return nil
	}
	c.OK(map[string]any{
		"logged_in":  true,
		"login_time": au.TS,
		"nickname":   au.Nickname,
		"account":    au.Account,
		"cookie_len": len(au.Cookie),
	})
	return nil
}

func (a *api) logout(c *httpapi.Ctx) error {
	if err := a.drive.clearAuth(c.R.Context()); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

// cookieSet saves the cookie even when verification fails, matching PHP. The
// caller is expected to read verified; the cookie itself is never echoed.
func (a *api) cookieSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	cookie := strings.TrimSpace(c.String("cookie", ""))
	if cookie == "" {
		return httpapi.NewError(400, "Cookie 为空")
	}
	info := a.drive.fetchUserInfo(ctx, cookie)
	au := auth{
		Cookie: cookie, TS: time.Now().Unix(), Nickname: info.Nickname,
		Account: info.Account, Source: "manual",
	}
	if err := a.drive.saveAuth(ctx, au); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"verified": info.OK, "nickname": info.Nickname})
	return nil
}

// ---------- HTTP plumbing ----------

type httpResp struct {
	status    int
	body      []byte
	setCookie []*http.Cookie
	location  string
	err       error
}

func (d *Drive) req(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader, cookie string) httpResp {
	if cookie != "" {
		headers["Cookie"] = cookie
	}
	resp, err := d.Client.Do(ctx, method, rawURL, headers, body)
	if err != nil {
		return httpResp{err: err}
	}
	return httpResp{
		status: resp.Status, body: resp.Body, setCookie: resp.Cookies, location: resp.Location,
	}
}

func nowMillis() string { return strconv.FormatInt(time.Now().UnixMilli(), 10) }

func casHeaders() map[string]string {
	return map[string]string{
		"accept":       "application/json, text/plain, */*",
		"content-type": "application/x-www-form-urlencoded",
		"origin":       "https://drive.uc.cn",
		"referer":      "https://drive.uc.cn/",
		"user-agent":   ucUserAgent,
	}
}

func apiHeaders(cookie string) map[string]string {
	h := map[string]string{
		"accept":          "application/json, text/plain, */*",
		"accept-language": "zh-CN,zh;q=0.9,en;q=0.8",
		"content-type":    "application/json;charset=UTF-8",
		"origin":          "https://drive.uc.cn",
		"referer":         "https://drive.uc.cn/",
		"sec-fetch-dest":  "empty",
		"sec-fetch-mode":  "cors",
		"sec-fetch-site":  "same-site",
		"user-agent":      ucUserAgent,
	}
	if ct := ctoken(cookie); ct != "" {
		h["x-ctoken"] = ct
	}
	return h
}

func ctoken(cookie string) string {
	for _, part := range strings.Split(cookie, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "ctoken=") {
			return strings.TrimPrefix(part, "ctoken=")
		}
	}
	return ""
}

// cookieJar is the ordered key=value accumulator the PHP code calls $jar.
type cookieJar map[string]string

func (j cookieJar) absorb(cookies []*http.Cookie) {
	for _, c := range cookies {
		if c.Name != "" {
			j[c.Name] = c.Value
		}
	}
}

func (j cookieJar) String() string {
	parts := make([]string, 0, len(j))
	for k, v := range j {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "; ")
}

// ---------- JSON helpers ----------

func jsonObj(b []byte) (map[string]any, bool) {
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return nil, false
	}
	return m, true
}

func objField(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return map[string]any{}
}

func strField(m map[string]any, key string) string {
	switch v := m[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return "true"
		}
		return "false"
	}
	return ""
}

func intField(m map[string]any, key string) int64 {
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t != "" && t != "0"
	}
	return true
}

func formBody(values url.Values) io.Reader { return strings.NewReader(values.Encode()) }

func jsonBody(v any) io.Reader {
	b, _ := json.Marshal(v)
	return strings.NewReader(string(b))
}

var errUploadNotConfigured = errors.New("uc: object storage not configured")
