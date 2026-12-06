package uploadhandler_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"github.com/fengling/share-server/internal/config"
	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type s3Request struct {
	Method, Path, ContentType, Auth, PayloadHash string
	Body                                         []byte
}

type fakeS3 struct {
	mu   sync.Mutex
	reqs []s3Request
}

func (f *fakeS3) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.reqs = append(f.reqs, s3Request{
		Method: r.Method, Path: r.URL.Path, ContentType: r.Header.Get("Content-Type"),
		Auth: r.Header.Get("Authorization"), PayloadHash: r.Header.Get("X-Amz-Content-Sha256"),
		Body: body,
	})
	f.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

func (f *fakeS3) last() s3Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.reqs) == 0 {
		return s3Request{}
	}
	return f.reqs[len(f.reqs)-1]
}

func setup(t *testing.T, s3URL string) (*httpapi.Server, *store.Memory) {
	t.Helper()
	cfg := &config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	clientCfg := s3.Config{}
	if s3URL != "" {
		clientCfg = s3.Config{
			Endpoint: s3URL, Bucket: "bucket", Region: "us-east-1",
			AccessKey: "AKIDEXAMPLE", SecretKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
			PublicURL: "https://cdn.test",
		}
	}
	uploadhandler.Register(reg, st, s3.New(clientCfg))
	return httpapi.New(cfg, st, reg, nil), st
}

func seedUser(t *testing.T, st *store.Memory, username, role string) (int64, string) {
	t.Helper()
	id, err := st.CreateUser(t.Context(), store.NewUser{
		Username: username, PasswordHash: "x", Nickname: username,
		Email: username + "@example.com", EmailVerified: 1, Role: role, IsActive: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	token := "tok-" + username
	if err := st.UpdateUserToken(t.Context(), id, token); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(t.Context(), id, token); err != nil {
		t.Fatal(err)
	}
	return id, token
}

func multipartBody(t *testing.T, filename, declaredType string, data []byte, fields map[string]string) (string, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if filename != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
		h.Set("Content-Type", declaredType)
		part, err := mw.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return mw.FormDataContentType(), &buf
}

func postMultipart(t *testing.T, srv http.Handler, action, token, filename, declared string, data []byte, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	ct, body := multipartBody(t, filename, declared, data, fields)
	req := httptest.NewRequest(http.MethodPost, "/api.php?action="+action, body)
	req.Header.Set("Content-Type", ct)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var e envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("not JSON: %v body=%s", err, rec.Body.String())
	}
	return e
}

func expectOK(t *testing.T, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 0 || e.Msg != "" {
		t.Fatalf("envelope code %d msg %q", e.Code, e.Msg)
	}
	return e
}

func expectErr(t *testing.T, rec *httptest.ResponseRecorder, status, code int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d, body %s", rec.Code, status, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != code || e.Msg != msg {
		t.Fatalf("got code %d msg %q, want %d %q", e.Code, e.Msg, code, msg)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: uint8(x % 255), B: 20, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func apkBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte("<manifest/>"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUploadRegistry(t *testing.T) {
	_, _ = setup(t, "http://127.0.0.1:1")
	st := store.NewMemory()
	reg := httpapi.NewRegistry()
	uploadhandler.Register(reg, st, s3.New(s3.Config{}))
	impl, total := reg.Stats()
	if total != 136 || impl != 5 {
		t.Fatalf("impl/total = %d/%d, want 5/136", impl, total)
	}
}

func TestSocialImageUploadValidAndCompressed(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, token := seedUser(t, st, "alice", "user")

	data := pngBytes(t, 2000, 1000)
	e := expectOK(t, postMultipart(t, srv, "social_image_upload", token, "photo.png", "image/png", data, nil))
	var d struct {
		URL           string `json:"url"`
		Width, Height int
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.URL, "https://cdn.test/chat/") || d.Width != 2000 || d.Height != 1000 {
		t.Fatalf("response: %s", e.Data)
	}
	req := fake.last()
	if req.Method != http.MethodPut || !strings.HasPrefix(req.Path, "/bucket/chat/") ||
		req.ContentType != "image/png" || !strings.Contains(req.Auth, "SignedHeaders=host;x-amz-content-sha256;x-amz-date") {
		t.Fatalf("s3 request: %+v", req)
	}
	// Compressed to max width 1600.
	cfg, err := png.DecodeConfig(bytes.NewReader(req.Body))
	if err != nil || cfg.Width != 1600 || cfg.Height != 800 {
		t.Fatalf("stored image config = %+v err=%v", cfg, err)
	}
}

func TestSocialImageUploadRejectsDisguisedAndMismatched(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, token := seedUser(t, st, "alice", "user")
	pngData := pngBytes(t, 20, 20)

	// PNG bytes with a .jpg name.
	expectErr(t, postMultipart(t, srv, "social_image_upload", token, "fake.jpg", "image/jpeg", pngData, nil),
		http.StatusBadRequest, 1, "只支持 jpg / png / webp 图片")
	// Correct extension but the declared content type lies.
	expectErr(t, postMultipart(t, srv, "social_image_upload", token, "fake.png", "image/jpeg", pngData, nil),
		http.StatusBadRequest, 1, "声明类型与实际内容不符")
	// Not an image at all.
	expectErr(t, postMultipart(t, srv, "social_image_upload", token, "x.png", "image/png", []byte("not an image"), nil),
		http.StatusBadRequest, 1, "这不是一张有效的图片")
	if len(fake.reqs) != 0 {
		t.Fatal("invalid uploads reached S3")
	}
}

func TestUserAvatarUploadUpdatesAvatar(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	uid, token := seedUser(t, st, "alice", "user")

	e := expectOK(t, postMultipart(t, srv, "user_avatar", token, "a.jpeg", "image/jpeg", jpegBytes(t, 800, 600), nil))
	var d struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(e.Data, &d)
	u, _ := st.FindUserByID(t.Context(), uid)
	if u.Avatar != d.URL || !strings.HasPrefix(d.URL, "https://cdn.test/avatars/") {
		t.Fatalf("avatar not updated: %+v url=%s", u, d.URL)
	}
	if fake.last().ContentType != "image/jpeg" {
		t.Fatalf("content type: %s", fake.last().ContentType)
	}
}

func TestUploadSizeAndTypeErrors(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, userToken := seedUser(t, st, "alice", "user")
	_, adminToken := seedUser(t, st, "root", "admin")

	e := expectOK(t, postMultipart(t, srv, "upload", adminToken, "a.png", "image/png", pngBytes(t, 30, 20), nil))
	var up struct {
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Size     int    `json:"size"`
	}
	_ = json.Unmarshal(e.Data, &up)
	if !strings.HasPrefix(up.Filename, "images/") || !strings.HasPrefix(up.URL, "https://cdn.test/images/") || up.Size <= 0 {
		t.Fatalf("upload image response: %s", e.Data)
	}

	big := bytes.Repeat([]byte{0}, 10<<20+1)
	expectErr(t, postMultipart(t, srv, "upload", userToken, "x.png", "image/png", pngBytes(t, 5, 5), nil),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")
	expectErr(t, postMultipart(t, srv, "upload_apk", userToken, "x.apk", "application/zip", apkBytes(t), nil),
		http.StatusForbidden, 403, "没有权限, 仅管理员可操作")
	expectErr(t, postMultipart(t, srv, "user_avatar", userToken, "big.png", "image/png", big, nil),
		http.StatusBadRequest, 1, "头像不能超过 10MB")
	expectErr(t, postMultipart(t, srv, "upload", adminToken, "big.png", "image/png", big, nil),
		http.StatusBadRequest, 1, "文件不能超过 10MB")
	// Wrong extension for the image branch.
	expectErr(t, postMultipart(t, srv, "upload", adminToken, "x.txt", "text/plain", []byte("x"), nil),
		http.StatusBadRequest, 1, "不支持的文件类型: txt")
	// PNG pretending to be JPEG in upload.
	expectErr(t, postMultipart(t, srv, "upload", adminToken, "fake.jpg", "image/jpeg", pngBytes(t, 10, 10), nil),
		http.StatusBadRequest, 1, "不支持的文件类型: jpg")
}

func TestUploadAPKAndKeyUniqueness(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, adminToken := seedUser(t, st, "root", "admin")
	apk := apkBytes(t)

	e := expectOK(t, postMultipart(t, srv, "upload_apk", adminToken, "app.apk",
		"application/vnd.android.package-archive", apk, nil))
	var d struct {
		URL  string `json:"url"`
		Size int64  `json:"size"`
	}
	_ = json.Unmarshal(e.Data, &d)
	if d.Size != int64(len(apk)) || !strings.HasPrefix(d.URL, "https://cdn.test/apk/fengling_") {
		t.Fatalf("apk response: %s", e.Data)
	}
	first := fake.last()
	if !strings.Contains(first.Path, "/bucket/apk/fengling_") {
		t.Fatalf("apk path: %s", first.Path)
	}
	expectOK(t, postMultipart(t, srv, "upload_apk", adminToken, "app.apk",
		"application/vnd.android.package-archive", apk, nil))
	second := fake.last()
	if first.Path == second.Path {
		t.Fatal("same-second APK uploads reused the same key")
	}

	expectErr(t, postMultipart(t, srv, "upload_apk", adminToken, "app.zip", "application/zip", apk, nil),
		http.StatusBadRequest, 1, "仅支持 .apk 文件")
	bad := zipWithOnly(t)
	expectErr(t, postMultipart(t, srv, "upload_apk", adminToken, "app.apk", "application/zip", bad, nil),
		http.StatusBadRequest, 1, "这不是有效的 APK 文件")

	// upload with type=apk returns filename + key.
	e = expectOK(t, postMultipart(t, srv, "upload", adminToken, "app.apk",
		"application/vnd.android.package-archive", apk, map[string]string{"type": "apk"}))
	var u struct {
		URL      string `json:"url"`
		Filename string `json:"filename"`
	}
	_ = json.Unmarshal(e.Data, &u)
	if !strings.HasPrefix(u.Filename, "files/") || !strings.HasPrefix(u.URL, "https://cdn.test/files/") {
		t.Fatalf("upload type=apk: %s", e.Data)
	}
}

func zipWithOnly(t *testing.T) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("readme.txt")
	_, _ = f.Write([]byte("not an apk"))
	_ = zw.Close()
	return buf.Bytes()
}

func TestMissingS3ConfigurationReturns500(t *testing.T) {
	srv, st := setup(t, "")
	_, token := seedUser(t, st, "alice", "user")
	rec := postMultipart(t, srv, "user_avatar", token, "a.png", "image/png", pngBytes(t, 5, 5), nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != 500 || !strings.HasPrefix(e.Msg, "对象存储未配置") {
		t.Fatalf("got code %d msg %q", e.Code, e.Msg)
	}
}

func TestMissingFile(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, token := seedUser(t, st, "alice", "user")
	expectErr(t, postMultipart(t, srv, "user_avatar", token, "", "", nil, nil),
		http.StatusBadRequest, 1, "未收到文件")
}

func TestSocialVideoUpload(t *testing.T) {
	fake := &fakeS3{}
	fs := httptest.NewServer(http.HandlerFunc(fake.handler))
	defer fs.Close()
	srv, st := setup(t, fs.URL)
	_, token := seedUser(t, st, "alice", "user")
	mp4 := append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, bytes.Repeat([]byte{0}, 64)...)

	e := expectOK(t, postMultipart(t, srv, "social_video_upload", token, "v.mp4", "video/mp4", mp4,
		map[string]string{"video_w": "640", "video_h": "360", "video_duration": "12"}))
	var d struct {
		URL                     string `json:"url"`
		Size                    int64  `json:"size"`
		Width, Height, Duration int
		Cleaned                 int `json:"cleaned"`
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Size != int64(len(mp4)) || d.Width != 640 || d.Height != 360 || d.Duration != 12 || d.Cleaned != 0 {
		t.Fatalf("video response: %s", e.Data)
	}
	if fake.last().ContentType != "video/mp4" {
		t.Fatalf("video content type: %s", fake.last().ContentType)
	}

	st.SetSetting("video_config", `{"enabled":0}`)
	expectErr(t, postMultipart(t, srv, "social_video_upload", token, "v.mp4", "video/mp4", mp4, nil),
		http.StatusBadRequest, 1, "视频消息功能未开启")
	st.SetSetting("video_config", `{"enabled":1,"max_mb":1}`)
	big := append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, bytes.Repeat([]byte{0}, 1<<20)...)
	expectErr(t, postMultipart(t, srv, "social_video_upload", token, "v.mp4", "video/mp4", big, nil),
		http.StatusBadRequest, 1, "视频不能超过 1MB")
	expectErr(t, postMultipart(t, srv, "social_video_upload", token, "v.mov", "video/quicktime", mp4, nil),
		http.StatusBadRequest, 1, "声明类型与实际内容不符")
	expectErr(t, postMultipart(t, srv, "social_video_upload", token, "v.mp4", "video/mp4", mp4,
		map[string]string{"video_w": "10001"}), http.StatusBadRequest, 1, "视频尺寸参数不合法")
}
