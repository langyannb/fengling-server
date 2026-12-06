// Package uploadhandler implements the five multipart upload actions. Every
// upload is validated by content (magic bytes / image decode / zip manifest),
// never by extension alone, and the object key is always server generated.
package uploadhandler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

type settingsStore interface {
	GetSetting(ctx context.Context, key string) (string, bool, error)
}

type api struct {
	store    store.Store
	profile  store.ProfileStore
	settings settingsStore
	s3       *s3.Client
}

func Register(r *httpapi.Registry, st store.Store, client *s3.Client) {
	ps, ok := st.(store.ProfileStore)
	if !ok {
		panic("store does not implement store.ProfileStore")
	}
	ss, ok := st.(settingsStore)
	if !ok {
		panic("store does not implement settingsStore")
	}
	a := &api{store: st, profile: ps, settings: ss, s3: client}
	r.Register("user_avatar", a.userAvatar)
	r.Register("upload", a.upload)
	r.Register("upload_apk", a.uploadAPK)
	r.Register("social_image_upload", a.socialImage)
	r.Register("social_video_upload", a.socialVideo)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("upload error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func (a *api) ensureS3() *httpapi.APIError {
	if a.s3 == nil {
		return httpapi.NewError(500, "对象存储未配置, 请联系管理员")
	}
	missing := a.s3.Config().Missing()
	if len(missing) > 0 {
		return httpapi.NewError(500, "对象存储未配置 ("+strings.Join(missing, ", ")+"), 请联系管理员补齐 config.php")
	}
	return nil
}

type openFileResult struct {
	file    multipart.File
	header  *multipart.FileHeader
	cleanup func()
}

func (a *api) openFile(c *httpapi.Ctx, maxBytes int64, tooLargeMsg string) (*openFileResult, *httpapi.APIError) {
	c.R.Body = http.MaxBytesReader(c.W, c.R.Body, maxBytes+2<<20)
	if err := c.R.ParseMultipartForm(32 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, httpapi.BadRequest(tooLargeMsg)
		}
		return nil, httpapi.BadRequest("读取文件失败")
	}
	file, header, err := c.R.FormFile("file")
	if err != nil {
		if c.R.MultipartForm != nil {
			_ = c.R.MultipartForm.RemoveAll()
		}
		return nil, httpapi.BadRequest("未收到文件")
	}
	cleanup := func() {
		_ = file.Close()
		if c.R.MultipartForm != nil {
			_ = c.R.MultipartForm.RemoveAll()
		}
	}
	if header.Size > maxBytes {
		cleanup()
		return nil, httpapi.BadRequest(tooLargeMsg)
	}
	return &openFileResult{file: file, header: header, cleanup: cleanup}, nil
}

func readFileBytes(file multipart.File, maxBytes int64) ([]byte, *httpapi.APIError) {
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, httpapi.BadRequest("读取文件失败")
	}
	if len(data) == 0 {
		return nil, httpapi.BadRequest("读取文件失败")
	}
	if int64(len(data)) > maxBytes {
		return nil, httpapi.BadRequest("文件过大")
	}
	return data, nil
}

func filenameExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	return strings.TrimPrefix(ext, ".")
}

func declaredImageOK(declared, mime string) bool {
	declared = strings.ToLower(strings.TrimSpace(declared))
	if declared == "" || declared == "application/octet-stream" {
		return true
	}
	if mime == "image/jpeg" && declared == "image/jpg" {
		return true
	}
	return declared == mime
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "00000000"
	}
	return hex.EncodeToString(b)
}

func objectKey(dir, ext string) string {
	return dir + "/" + time.Now().Format("20060102150405") + "_" + randomHex(4) + "." + ext
}

func extForMIME(mime string) string {
	switch mime {
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	case "video/mp4":
		return "mp4"
	case "video/quicktime":
		return "mov"
	case "video/webm":
		return "webm"
	case "video/x-matroska":
		return "mkv"
	}
	return ""
}

type videoConfig struct {
	Enabled int
	MaxMB   int
}

func (a *api) videoConfig(c *httpapi.Ctx) (videoConfig, error) {
	out := videoConfig{Enabled: 1, MaxMB: 100}
	raw, ok, err := a.settings.GetSetting(c.R.Context(), "video_config")
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return out, err
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return out, nil
	}
	if v, ok := m["enabled"]; ok {
		out.Enabled = boolFlag(v)
	}
	if n, ok := numeric(m["max_mb"]); ok {
		out.MaxMB = n
	}
	if out.MaxMB < 1 {
		out.MaxMB = 1
	}
	if out.MaxMB > 500 {
		out.MaxMB = 500
	}
	return out, nil
}

func boolFlag(v any) int {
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

func numeric(v any) (int, bool) {
	switch t := v.(type) {
	case float64:
		return int(t), true
	case int:
		return t, true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		return n, err == nil
	}
	return 0, false
}
