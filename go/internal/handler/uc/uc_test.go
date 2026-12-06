package uchandler

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fengling/share-server/internal/config"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/safehttp"
	"github.com/fengling/share-server/internal/store"
)

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type plainClient struct{ c *http.Client }

func (p plainClient) Do(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error) {
	return p.do(p.c, ctx, method, rawURL, headers, body)
}

func (p plainClient) DoNoRedirect(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error) {
	hc := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return p.do(hc, ctx, method, rawURL, headers, body)
}

func (p plainClient) do(hc *http.Client, ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*safehttp.Response, error) {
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
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	return &safehttp.Response{
		Status: resp.StatusCode, Header: resp.Header, Body: data,
		Location: resp.Header.Get("Location"), Cookies: resp.Cookies(),
	}, nil
}

// fakeUC is the UC upstream the Drive talks to.
type fakeUC struct {
	srv          *httptest.Server
	pollBody     string
	userBody     string
	shareToken   string
	shareDetail  string
	subDetail    string
	files        map[string][]byte
	downloadPath string
}

func newFakeUC(t *testing.T) *fakeUC {
	t.Helper()
	f := &fakeUC{
		pollBody:   `{"status":4000101,"message":"scanned"}`,
		userBody:   `{"code":0,"data":{"nickname":"UCUser","mask_mobile":"138****0000"}}`,
		shareToken: `{"code":0,"data":{"stoken":"st-1"}}`,
		shareDetail: `{"code":0,"data":{"list":[
			{"file_name":"shot.png","size":2048,"fid":"f_img","share_fid_token":"t_img","file_type":2},
			{"file_name":"Game 2.3.4.apk","size":1048576,"fid":"f_apk","share_fid_token":"t_apk","file_type":2},
			{"file_name":"folder","size":0,"fid":"f_dir","dir":true,"file":false}
		]}}`,
		subDetail: `{"code":0,"data":{"list":[
			{"file_name":"extra.jpg","size":4096,"fid":"f_extra","share_fid_token":"t_extra","file_type":2}
		]}}`,
		files: map[string][]byte{},
	}
	pngData := onePixelPNG(t)
	apkData := buildAPK(t)
	f.files["f_img"] = pngData
	f.files["f_extra"] = pngData
	f.files["f_apk"] = apkData

	mux := http.NewServeMux()
	mux.HandleFunc("/cas/getTokenForQrcodeLogin", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":2000000,"data":{"members":{"token":"qrtoken"}}}`)
	})
	mux.HandleFunc("/cas/getServiceTicketByQrcodeToken", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, f.pollBody)
	})
	mux.HandleFunc("/api/user/info", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, f.userBody)
	})
	mux.HandleFunc("/api/share/sharepage/token", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, f.shareToken)
	})
	mux.HandleFunc("/api/share/sharepage/detail", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pdir_fid") == "f_dir" {
			io.WriteString(w, f.subDetail)
			return
		}
		io.WriteString(w, f.shareDetail)
	})
	mux.HandleFunc("/api/file/download", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Fids []string `json:"fids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		fid := ""
		if len(body.Fids) > 0 {
			fid = body.Fids[0]
		}
		io.WriteString(w, `{"code":0,"data":[{"download_url":"`+f.srv.URL+`/dl/`+fid+`"}]}`)
	})
	mux.HandleFunc("/api/auth/pc/flush", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "__puus", Value: "fresh"})
		io.WriteString(w, `{"code":0}`)
	})
	mux.HandleFunc("/dl/", func(w http.ResponseWriter, r *http.Request) {
		fid := strings.TrimPrefix(r.URL.Path, "/dl/")
		data, ok := f.files[fid]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	})
	mux.HandleFunc("/web/", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "ctoken", Value: "fromweb"})
		io.WriteString(w, "<html></html>")
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeUC) drive(st *store.Memory) *Drive {
	return &Drive{
		APIBase: f.srv.URL + "/api", CASBase: f.srv.URL + "/cas", WebBase: f.srv.URL + "/web",
		Client: plainClient{c: &http.Client{}}, NoRedirect: plainClient{c: &http.Client{}},
		settings: st,
		upload: func(ctx context.Context, key string, data []byte, contentType string) (string, error) {
			return "https://cdn.example/" + key, nil
		},
	}
}

func setup(t *testing.T) (http.Handler, *store.Memory, *api, *fakeUC) {
	t.Helper()
	st := store.NewMemory()
	up := newFakeUC(t)
	reg := httpapi.NewRegistry()
	a := &api{drive: up.drive(st)}
	a.register(reg)
	srv := httpapi.New(&config.Config{Store: "memory", ClientIPHeader: "X-Real-IP"}, st, reg, nil)
	return srv, st, a, up
}

func seedUser(t *testing.T, st *store.Memory, username, role string) string {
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
	return token
}

func post(srv http.Handler, action, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api.php?action="+action, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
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
	if e.Code != 0 {
		t.Fatalf("code %d msg %q", e.Code, e.Msg)
	}
	return e
}

func expectErr(t *testing.T, rec *httptest.ResponseRecorder, status, code int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d want %d body %s", rec.Code, status, rec.Body.String())
	}
	e := decode(t, rec)
	if e.Code != code || e.Msg != msg {
		t.Fatalf("got %d %q want %d %q", e.Code, e.Msg, code, msg)
	}
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func onePixelPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// buildAPK writes a zip with a minimal binary AndroidManifest.xml and an icon.
func buildAPK(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	w.Write(buildManifest())
	w, err = zw.Create("res/mipmap-xxxhdpi/ic_launcher.png")
	if err != nil {
		t.Fatal(err)
	}
	w.Write(onePixelPNG(t))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildManifest() []byte {
	strs := []string{"manifest", "package", "versionName", "versionCode", "com.test.app", "2.3.4"}
	var data []byte
	offsets := make([]uint32, len(strs))
	for i, s := range strs {
		offsets[i] = uint32(len(data))
		data = append(data, byte(len([]rune(s))), byte(len(s)))
		data = append(data, s...)
		data = append(data, 0)
	}
	pool := make([]byte, 28+4*len(strs))
	binary.LittleEndian.PutUint16(pool[0:], 0x0001)
	binary.LittleEndian.PutUint16(pool[2:], 28)
	binary.LittleEndian.PutUint32(pool[4:], uint32(len(pool)+len(data)))
	binary.LittleEndian.PutUint32(pool[8:], uint32(len(strs)))
	binary.LittleEndian.PutUint32(pool[16:], 0x100)
	binary.LittleEndian.PutUint32(pool[20:], uint32(28+4*len(strs)))
	for i, off := range offsets {
		binary.LittleEndian.PutUint32(pool[28+i*4:], off)
	}
	pool = append(pool, data...)

	attrs := []struct {
		name     uint32
		raw      uint32
		dataType byte
		data     uint32
	}{
		{1, 4, 0x03, 0},
		{2, 5, 0x03, 0},
		{3, 0xFFFFFFFF, 0x10, 123},
	}
	elem := make([]byte, 36+20*len(attrs))
	binary.LittleEndian.PutUint16(elem[0:], 0x0102)
	binary.LittleEndian.PutUint16(elem[2:], 16)
	binary.LittleEndian.PutUint32(elem[4:], uint32(len(elem)))
	binary.LittleEndian.PutUint32(elem[16:], 0xFFFFFFFF)
	binary.LittleEndian.PutUint32(elem[20:], 0)
	binary.LittleEndian.PutUint16(elem[24:], 20)
	binary.LittleEndian.PutUint16(elem[26:], 20)
	binary.LittleEndian.PutUint16(elem[28:], uint16(len(attrs)))
	for i, a := range attrs {
		off := 36 + i*20
		binary.LittleEndian.PutUint32(elem[off+4:], a.name)
		binary.LittleEndian.PutUint32(elem[off+8:], a.raw)
		elem[off+15] = a.dataType
		binary.LittleEndian.PutUint32(elem[off+16:], a.data)
	}

	body := append(pool, elem...)
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header[0:], 0x00080003)
	binary.LittleEndian.PutUint32(header[4:], uint32(8+len(body)))
	return append(header, body...)
}

func TestUCAuthMatrix(t *testing.T) {
	srv, st, _, _ := setup(t)
	normal := seedUser(t, st, "user", "user")
	admin := seedUser(t, st, "root", "admin")
	actions := []string{
		"uc_status", "uc_qr_create", "uc_qr_poll", "uc_cookie_set",
		"uc_logout", "uc_resolve", "uc_import",
	}
	for _, action := range actions {
		anon := post(srv, action, `{}`, nil)
		if anon.Code != http.StatusUnauthorized {
			t.Fatalf("%s anon: %d", action, anon.Code)
		}
		norm := post(srv, action, `{}`, bearer(normal))
		if norm.Code != http.StatusForbidden {
			t.Fatalf("%s normal: %d", action, norm.Code)
		}
		adm := post(srv, action, `{}`, bearer(admin))
		if adm.Code == http.StatusForbidden {
			t.Fatalf("%s admin rejected: %d %s", action, adm.Code, adm.Body.String())
		}
		if adm.Code == http.StatusUnauthorized {
			msg := decode(t, adm).Msg
			if msg == "未登录" || msg == "登录已失效" {
				t.Fatalf("%s admin not authenticated: %d %s", action, adm.Code, adm.Body.String())
			}
		}
	}
}

func TestUCLoginAndStatus(t *testing.T) {
	srv, st, _, up := setup(t)
	admin := seedUser(t, st, "root", "admin")

	rec := post(srv, "uc_status", `{}`, bearer(admin))
	e := expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"logged_in":false`) {
		t.Fatalf("status: %s", e.Data)
	}

	expectErr(t, post(srv, "uc_cookie_set", `{"cookie":"  "}`, bearer(admin)),
		http.StatusBadRequest, 400, "Cookie 为空")

	// verified=false still saves the cookie (PHP behaviour), but the cookie
	// itself must never be echoed.
	up.userBody = `{"code":100,"message":"expired"}`
	secret := "ctoken=SECRET123; __puus=abc"
	rec = post(srv, "uc_cookie_set", `{"cookie":"`+secret+`"}`, bearer(admin))
	e = expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"verified":false`) {
		t.Fatalf("cookie_set: %s", e.Data)
	}
	if strings.Contains(rec.Body.String(), "SECRET123") {
		t.Fatal("cookie leaked in response")
	}
	rec = post(srv, "uc_status", `{}`, bearer(admin))
	e = expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"logged_in":true`) || strings.Contains(rec.Body.String(), "SECRET123") {
		t.Fatalf("status after cookie_set: %s", e.Data)
	}

	expectOK(t, post(srv, "uc_logout", `{}`, bearer(admin)))
	rec = post(srv, "uc_status", `{}`, bearer(admin))
	if !strings.Contains(string(rec.Body.String()), `"logged_in":false`) {
		t.Fatalf("status after logout: %s", rec.Body.String())
	}
}

func TestUCQRFlow(t *testing.T) {
	srv, st, _, up := setup(t)
	admin := seedUser(t, st, "root", "admin")

	rec := post(srv, "uc_qr_create", `{}`, bearer(admin))
	e := expectOK(t, rec)
	var qr struct {
		Token     string `json:"token"`
		QRURL     string `json:"qr_url"`
		ExpiresIn int    `json:"expires_in"`
	}
	_ = json.Unmarshal(e.Data, &qr)
	if qr.Token != "qrtoken" || !strings.Contains(qr.QRURL, "token=qrtoken") || qr.ExpiresIn != 600 {
		t.Fatalf("qr_create: %s", e.Data)
	}

	expectErr(t, post(srv, "uc_qr_poll", `{}`, bearer(admin)),
		http.StatusBadRequest, 400, "缺少 token")

	rec = post(srv, "uc_qr_poll", `{"token":"qrtoken"}`, bearer(admin))
	e = expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"state":"scanned"`) {
		t.Fatalf("poll scanned: %s", e.Data)
	}

	up.pollBody = `{"status":2000000,"data":{"members":{"ticket":"tk"}}}`
	rec = post(srv, "uc_qr_poll", `{"token":"qrtoken"}`, bearer(admin))
	e = expectOK(t, rec)
	if !strings.Contains(string(e.Data), `"state":"ok"`) || !strings.Contains(string(e.Data), `"nickname":"UCUser"`) {
		t.Fatalf("poll ok: %s", e.Data)
	}
	rec = post(srv, "uc_status", `{}`, bearer(admin))
	if !strings.Contains(rec.Body.String(), `"logged_in":true`) {
		t.Fatalf("status after qr ok: %s", rec.Body.String())
	}
}

func TestUCResolve(t *testing.T) {
	srv, st, a, up := setup(t)
	admin := seedUser(t, st, "root", "admin")

	expectErr(t, post(srv, "uc_resolve", `{"url":"https://drive.uc.cn/s/abc123"}`, bearer(admin)),
		http.StatusUnauthorized, 401, "UC 账号未登录，请先在后台扫码登录")

	if err := a.drive.saveAuth(t.Context(), auth{Cookie: "ctoken=c", TS: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	expectErr(t, post(srv, "uc_resolve", `{"url":"not a link"}`, bearer(admin)),
		http.StatusBadRequest, 400, "无法识别 UC 分享链接")

	rec := post(srv, "uc_resolve", `{"url":"https://drive.uc.cn/s/abc123","pwd":"1"}`, bearer(admin))
	e := expectOK(t, rec)
	var data struct {
		ShareKey string   `json:"share_key"`
		Stoken   string   `json:"stoken"`
		Files    []ucFile `json:"files"`
		Suggest  struct {
			File    string   `json:"file"`
			Name    string   `json:"name"`
			Version string   `json:"version"`
			Kind    string   `json:"kind"`
			HasAPK  bool     `json:"has_apk"`
			Images  []string `json:"images"`
		} `json:"suggest"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	if data.ShareKey != "abc123" || data.Stoken != "st-1" {
		t.Fatalf("resolve: %s", e.Data)
	}
	// 3 top-level + 1 from the sub-directory.
	if len(data.Files) != 4 {
		t.Fatalf("files = %d: %s", len(data.Files), e.Data)
	}
	last := data.Files[3]
	if last.Name != "extra.jpg" || last.Parent != "folder" {
		t.Fatalf("sub-dir entry: %+v", last)
	}
	if data.Suggest.File != "Game 2.3.4.apk" || data.Suggest.Kind != "apk" || !data.Suggest.HasAPK {
		t.Fatalf("suggest: %+v", data.Suggest)
	}
	if data.Suggest.Name != "Game" || data.Suggest.Version != "2.3.4" {
		t.Fatalf("guess: %+v", data.Suggest)
	}
	if len(data.Suggest.Images) != 2 {
		t.Fatalf("images: %+v", data.Suggest.Images)
	}

	up.shareToken = `{"code":40004,"message":"passcode error"}`
	expectErr(t, post(srv, "uc_resolve", `{"url":"https://drive.uc.cn/s/abc123"}`, bearer(admin)),
		http.StatusBadRequest, 400, "提取码不正确或需要提取码")

	up.shareToken = `not json`
	expectErr(t, post(srv, "uc_resolve", `{"url":"https://drive.uc.cn/s/abc123"}`, bearer(admin)),
		http.StatusBadGateway, 502, "UC 接口无响应 (HTTP 200)")

	up.shareToken = `{"code":0,"data":{}}`
	expectErr(t, post(srv, "uc_resolve", `{"url":"https://drive.uc.cn/s/abc123"}`, bearer(admin)),
		http.StatusBadGateway, 502, "未取到 stoken")
}

func TestUCImport(t *testing.T) {
	srv, st, a, up := setup(t)
	admin := seedUser(t, st, "root", "admin")
	if err := a.drive.saveAuth(t.Context(), auth{Cookie: "ctoken=c", TS: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}

	rec := post(srv, "uc_import", `{"url":"https://drive.uc.cn/s/abc123","kind":"all"}`, bearer(admin))
	e := expectOK(t, rec)
	var res importResult
	if err := json.Unmarshal(e.Data, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Images) != 2 {
		t.Fatalf("images: %+v (errors %v)", res.Images, res.Errors)
	}
	for _, u := range res.Images {
		if !strings.HasPrefix(u, "https://cdn.example/screenshots/") {
			t.Fatalf("image url: %s", u)
		}
	}
	if res.APK == nil {
		t.Fatalf("apk missing: errors %v", res.Errors)
	}
	if res.APK.File != "Game 2.3.4.apk" || res.APK.Package != "com.test.app" ||
		res.APK.VersionName != "2.3.4" || res.APK.VersionCode != 123 {
		t.Fatalf("apk: %+v", res.APK)
	}
	if !strings.HasPrefix(res.APK.IconURL, "https://cdn.example/icons/") {
		t.Fatalf("icon url: %q errors %v", res.APK.IconURL, res.Errors)
	}

	// Partial failure must survive: no apk in the share -> code 0 + errors.
	up.shareDetail = `{"code":0,"data":{"list":[
		{"file_name":"shot.png","size":2048,"fid":"f_img","share_fid_token":"t_img","file_type":2}
	]}}`
	rec = post(srv, "uc_import", `{"url":"https://drive.uc.cn/s/abc123","kind":"all"}`, bearer(admin))
	e = expectOK(t, rec)
	res = importResult{}
	_ = json.Unmarshal(e.Data, &res)
	if res.APK != nil {
		t.Fatalf("apk should be null: %s", e.Data)
	}
	found := false
	for _, msg := range res.Errors {
		if msg == "分享里没有 apk 文件" {
			found = true
		}
	}
	if !found {
		t.Fatalf("errors not passed through: %v", res.Errors)
	}

	// Unauthenticated import.
	expectOK(t, post(srv, "uc_logout", `{}`, bearer(admin)))
	expectErr(t, post(srv, "uc_import", `{"url":"https://drive.uc.cn/s/abc123"}`, bearer(admin)),
		http.StatusUnauthorized, 401, "UC 账号未登录，请先扫码登录")
}

func TestAPKParsingWithoutManifest(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("classes.dex")
	w.Write([]byte("dex"))
	_ = zw.Close()
	p := parseAPK(buf.Bytes())
	if p.Package != "" || p.Error != "APK 内没有 AndroidManifest.xml" {
		t.Fatalf("missing manifest: %+v", p)
	}
}
