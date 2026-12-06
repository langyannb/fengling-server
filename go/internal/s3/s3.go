// Package s3 implements the small subset of the S3 REST API the uploads need:
// a SigV4-signed PUT with path-style addressing. No AWS SDK.
package s3

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

// Config is the complete object-store configuration.
type Config struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	PublicURL string
}

// Missing lists empty configuration keys.
func (c Config) Missing() []string {
	out := []string{}
	for _, f := range []struct {
		name  string
		value string
	}{
		{"S3_ENDPOINT", c.Endpoint},
		{"S3_BUCKET", c.Bucket},
		{"S3_REGION", c.Region},
		{"S3_ACCESS_KEY", c.AccessKey},
		{"S3_SECRET_KEY", c.SecretKey},
		{"S3_PUBLIC_URL", c.PublicURL},
	} {
		if strings.TrimSpace(f.value) == "" {
			out = append(out, f.name)
		}
	}
	return out
}

// ErrNotConfigured is returned when any required setting is empty.
var ErrNotConfigured = errors.New("s3: not configured")

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{
		Timeout: 5 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			// A redirected PUT would change the signing host/URI.
			return http.ErrUseLastResponse
		},
	}}
}

func (c *Client) Config() Config { return c.cfg }

// Put uploads one object and returns its public URL.
func (c *Client) Put(ctx context.Context, key string, body []byte, contentType string) (string, error) {
	return c.PutStream(ctx, key, bytes.NewReader(body), int64(len(body)), contentType)
}

// PutStream uploads from a seekable reader (used for large APKs without loading
// the whole file into memory twice).
func (c *Client) PutStream(ctx context.Context, key string, body io.ReadSeeker, size int64, contentType string) (string, error) {
	if miss := c.cfg.Missing(); len(miss) > 0 {
		return "", fmt.Errorf("%w: %s", ErrNotConfigured, strings.Join(miss, ", "))
	}
	if key == "" || strings.Contains(key, "..") || strings.HasPrefix(key, "/") {
		return "", errors.New("s3: invalid key")
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, body); err != nil {
		return "", err
	}
	payloadHash := hex.EncodeToString(hash.Sum(nil))
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	endpoint, err := url.Parse(c.cfg.Endpoint)
	if err != nil {
		return "", err
	}
	if endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return "", errors.New("s3: endpoint must be http(s)")
	}
	host := endpoint.Host
	canonicalURI := "/" + escapePath(c.cfg.Bucket+"/"+key)
	target := strings.TrimRight(endpoint.String(), "/") + canonicalURI
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	auth := SignV4("PUT", canonicalURI, "", host, c.cfg.Region, "s3",
		c.cfg.AccessKey, c.cfg.SecretKey, amzDate, payloadHash,
		[]string{"host", "x-amz-content-sha256", "x-amz-date"},
		map[string]string{
			"host":                 host,
			"x-amz-content-sha256": payloadHash,
			"x-amz-date":           amzDate,
		})

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, body)
	if err != nil {
		return "", err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("Authorization", auth)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("s3: upload failed: HTTP %d", resp.StatusCode)
	}
	return strings.TrimRight(c.cfg.PublicURL, "/") + "/" + key, nil
}

func escapePath(v string) string {
	parts := strings.Split(v, "/")
	for i, p := range parts {
		parts[i] = escapeSegment(p)
	}
	return strings.Join(parts, "/")
}

func escapeSegment(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

// SignV4 returns the Authorization header value. It is exported so tests can
// pin it against AWS's published vectors.
func SignV4(method, canonicalURI, canonicalQuery, host, region, service,
	accessKey, secretKey, amzDate, payloadHash string,
	signedHeaders []string, headerValues map[string]string) string {
	headers := append([]string(nil), signedHeaders...)
	sort.Strings(headers)
	var canonicalHeaders strings.Builder
	for _, h := range headers {
		canonicalHeaders.WriteString(h)
		canonicalHeaders.WriteString(":")
		canonicalHeaders.WriteString(strings.TrimSpace(headerValues[h]))
		canonicalHeaders.WriteString("\n")
	}
	signed := strings.Join(headers, ";")
	canonicalRequest := method + "\n" + canonicalURI + "\n" + canonicalQuery + "\n" +
		canonicalHeaders.String() + "\n" + signed + "\n" + payloadHash

	scopeDate := amzDate[:8]
	scope := scopeDate + "/" + region + "/" + service + "/aws4_request"
	crHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(crHash[:])
	key := deriveKey(secretKey, scopeDate, region, service)
	sig := hmacSHA256(key, stringToSign)
	return "AWS4-HMAC-SHA256 Credential=" + accessKey + "/" + scope +
		", SignedHeaders=" + signed + ", Signature=" + hex.EncodeToString(sig)
}

// DeriveSigningKey exposes the kSigning value for the AWS key-derivation vector
// (secret, 20150830, us-east-1, iam).
func DeriveSigningKey(secret, date, region, service string) []byte {
	return deriveKey(secret, date, region, service)
}

func deriveKey(secret, date, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), date)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	return hmacSHA256(kService, "aws4_request")
}

func hmacSHA256(key []byte, msg string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(msg))
	return h.Sum(nil)
}

// JoinPath is a small helper kept here so callers do not hand-build object keys.
func JoinPath(parts ...string) string { return path.Join(parts...) }

// Delete removes one object. A 404 counts as success: the caller wants the
// object gone, not to learn whether it was still there.
func (c *Client) Delete(ctx context.Context, key string) error {
	if miss := c.cfg.Missing(); len(miss) > 0 {
		return fmt.Errorf("%w: %s", ErrNotConfigured, strings.Join(miss, ", "))
	}
	if key == "" || strings.Contains(key, "..") || strings.HasPrefix(key, "/") {
		return errors.New("s3: invalid key")
	}
	endpoint, err := url.Parse(c.cfg.Endpoint)
	if err != nil {
		return err
	}
	if endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return errors.New("s3: endpoint must be http(s)")
	}
	empty := sha256.Sum256(nil)
	payloadHash := hex.EncodeToString(empty[:])
	host := endpoint.Host
	canonicalURI := "/" + escapePath(c.cfg.Bucket+"/"+key)
	target := strings.TrimRight(endpoint.String(), "/") + canonicalURI
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	auth := SignV4("DELETE", canonicalURI, "", host, c.cfg.Region, "s3",
		c.cfg.AccessKey, c.cfg.SecretKey, amzDate, payloadHash,
		[]string{"host", "x-amz-content-sha256", "x-amz-date"},
		map[string]string{
			"host":                 host,
			"x-amz-content-sha256": payloadHash,
			"x-amz-date":           amzDate,
		})
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("Authorization", auth)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("s3: delete failed: HTTP %d", resp.StatusCode)
	}
	return nil
}
