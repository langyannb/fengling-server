// Package safehttp builds outbound HTTP clients that cannot be aimed at the
// server's own network. The IP check runs in the dialer's Control hook, after
// DNS resolution and before connect, so a name that resolves to an internal
// address (including DNS rebinding) is refused on every attempt, redirects
// included.
package safehttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ErrBlockedAddress is returned when a target resolves to a non-public IP.
var ErrBlockedAddress = errors.New("safehttp: address is not public")

// ErrScheme is returned for anything but http/https.
var ErrScheme = errors.New("safehttp: only http(s) is allowed")

// CheckURL validates the scheme and host shape before a request is built.
func CheckURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ErrScheme
	}
	if u.Host == "" {
		return errors.New("safehttp: missing host")
	}
	return nil
}

// BlockedIP reports whether ip belongs to a range the server must never call:
// loopback, private, link-local, unspecified, multicast and CGNAT.
func BlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	// 100.64.0.0/10 carrier-grade NAT.
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return true
	}
	return false
}

// Client is a minimal HTTP client with the SSRF guard baked in.
type Client struct {
	http           *http.Client
	httpNoRedirect *http.Client
	maxBody        int64
}

// New builds a client. maxRedirects <= 0 disables redirects; maxBody caps any
// response read through Do.
func New(maxRedirects int, maxBody int64) *Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if ip == nil || BlockedIP(ip) {
				return ErrBlockedAddress
			}
			return nil
		},
	}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		DisableKeepAlives:     true,
	}
	c := &Client{maxBody: maxBody, http: &http.Client{Transport: transport}}
	c.http.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if maxRedirects <= 0 {
			return http.ErrUseLastResponse
		}
		if len(via) >= maxRedirects {
			return errors.New("safehttp: too many redirects")
		}
		return CheckURL(req.URL.String())
	}
	c.httpNoRedirect = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return c
}

// Response is what Do returns: enough of http.Response for the UC/player code.
type Response struct {
	Status   int
	Header   http.Header
	Body     []byte
	Location string
	Cookies  []*http.Cookie
}

// Do performs one request. ctx controls the deadline; callers pass the timeout
// their upstream needs (6s for player, 30s for UC calls).
func (c *Client) Do(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*Response, error) {
	return c.doWith(ctx, c.http, method, rawURL, headers, body)
}

func (c *Client) doWith(ctx context.Context, hc *http.Client, method, rawURL string, headers map[string]string, body io.Reader) (*Response, error) {
	if err := CheckURL(rawURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, c.maxBody+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > c.maxBody {
		return nil, fmt.Errorf("safehttp: response body exceeds %d bytes", c.maxBody)
	}
	return &Response{
		Status:   resp.StatusCode,
		Header:   resp.Header,
		Body:     data,
		Location: resp.Header.Get("Location"),
		Cookies:  resp.Cookies(),
	}, nil
}

// DoNoRedirect is Do without following Location, for the UC login flow which
// walks each redirect itself to collect Set-Cookie.
func (c *Client) DoNoRedirect(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*Response, error) {
	return c.doWith(ctx, c.httpNoRedirect, method, rawURL, headers, body)
}

// Get is Do with GET and no body.
func (c *Client) Get(ctx context.Context, rawURL string, headers map[string]string) (*Response, error) {
	return c.Do(ctx, http.MethodGet, rawURL, headers, nil)
}
