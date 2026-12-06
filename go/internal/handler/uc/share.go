package uchandler

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

type ucFile struct {
	Name     string  `json:"name"`
	Size     int64   `json:"size"`
	SizeMB   float64 `json:"size_mb"`
	IsDir    bool    `json:"isdir"`
	FID      string  `json:"fid"`
	FIDToken string  `json:"fid_token"`
	Ext      string  `json:"ext"`
	Updated  string  `json:"updated"`
	Parent   string  `json:"parent,omitempty"`
}

type resolveResult struct {
	ShareKey string
	Stoken   string
	Files    []ucFile
}

var (
	sharePathRe = regexp.MustCompile(`/s/([a-zA-Z0-9]+)`)
	shareKeyRe  = regexp.MustCompile(`(?:pwd_id|share_id)=([a-zA-Z0-9]+)`)
	shareRawRe  = regexp.MustCompile(`^[a-zA-Z0-9]{8,}$`)
)

// shareKey is UcDrive::shareKey.
func shareKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if m := sharePathRe.FindStringSubmatch(raw); m != nil {
		return m[1]
	}
	if m := shareKeyRe.FindStringSubmatch(raw); m != nil {
		return m[1]
	}
	if shareRawRe.MatchString(raw) {
		return raw
	}
	return ""
}

func (a *api) resolve(c *httpapi.Ctx) error {
	ctx, cancel := context.WithTimeout(c.R.Context(), 60*time.Second)
	defer cancel()
	d := a.drive
	res, err := d.resolve(ctx, c.String("url", ""), c.String("pwd", ""))
	if err != nil {
		if err.code == 500 {
			return internal(c, errors.New(err.msg))
		}
		code := 502
		if err.code == 401 {
			code = 401
		} else if err.code == 400 || err.needPwd {
			code = 400
		}
		return httpapi.NewError(code, err.msg)
	}
	c.OK(map[string]any{
		"share_key": res.ShareKey,
		"stoken":    res.Stoken,
		"files":     res.Files,
		"suggest":   suggest(res.Files),
	})
	return nil
}

// suggest is the heuristic block the uc_resolve case builds.
func suggest(files []ucFile) map[string]any {
	rank := map[string]int{"apk": 5, "zip": 4, "rar": 4, "7z": 4, "xapk": 3, "apks": 3}
	var main *ucFile
	mainWeight := 0
	for i := range files {
		f := &files[i]
		if f.IsDir {
			continue
		}
		w := rank[f.Ext]
		if w == 0 {
			w = 1
		}
		if main == nil || w > mainWeight || (w == mainWeight && f.Size > main.Size) {
			main = f
			mainWeight = w
		}
	}
	out := map[string]any{
		"file": "", "name": "", "version": "", "size_mb": 0.0, "kind": "",
		"has_apk": false, "images": []string{}, "packages": []string{},
	}
	images := []string{}
	packages := []string{}
	if main != nil {
		name, version := guessNameVersion(main.Name)
		out["file"] = main.Name
		out["name"] = name
		out["version"] = version
		out["size_mb"] = main.SizeMB
		out["kind"] = main.Ext
	}
	for _, f := range files {
		if f.IsDir {
			continue
		}
		if f.Ext == "apk" {
			out["has_apk"] = true
		}
		switch f.Ext {
		case "jpg", "jpeg", "png", "webp":
			images = append(images, f.Name)
		}
		switch f.Ext {
		case "apk", "zip", "rar", "7z", "xapk", "apks":
			packages = append(packages, f.Name)
		}
	}
	out["images"] = images
	out["packages"] = packages
	return out
}

func (d *Drive) resolve(ctx context.Context, shareURL, pwd string) (*resolveResult, *ucError) {
	au, err := d.loadAuth(ctx)
	if err != nil {
		return nil, &ucError{code: 500, msg: "服务器错误"}
	}
	if au.Cookie == "" {
		return nil, &ucError{code: 401, msg: "UC 账号未登录，请先在后台扫码登录"}
	}
	key := shareKey(shareURL)
	if key == "" {
		return nil, &ucError{code: 400, msg: "无法识别 UC 分享链接"}
	}
	cookie := au.Cookie

	resp := d.req(ctx, http.MethodPost,
		d.APIBase+"/share/sharepage/token?entry=ft&fr=pc&pr=UCBrowser",
		apiHeaders(cookie),
		jsonBody(map[string]any{"share_for_transfer": true, "pwd_id": key, "passcode": pwd}),
		cookie)
	if resp.err != nil {
		return nil, &ucError{code: 502, msg: "UC 接口无响应 (HTTP 0)"}
	}
	j, ok := jsonObj(resp.body)
	if !ok {
		return nil, &ucError{code: 502, msg: "UC 接口无响应 (HTTP " + itoa(resp.status) + ")"}
	}
	if intField(j, "code") != 0 {
		msg := strField(j, "message")
		if msg == "" {
			msg = "未知错误"
		}
		lower := strings.ToLower(msg)
		if intField(j, "code") == 40004 || strings.Contains(lower, "passcode") || strings.Contains(msg, "密码") {
			return nil, &ucError{code: 403, msg: "提取码不正确或需要提取码", needPwd: true}
		}
		return nil, &ucError{code: 403, msg: "解析失败：" + msg}
	}
	stoken := strField(objField(j, "data"), "stoken")
	if stoken == "" {
		return nil, &ucError{code: 403, msg: "未取到 stoken"}
	}

	list, lerr := d.listDir(ctx, key, stoken, "0", cookie, pwd)
	if lerr != "" {
		return nil, &ucError{code: 502, msg: lerr}
	}
	flat := make([]ucFile, 0, len(list))
	for _, f := range list {
		flat = append(flat, normFile(f))
	}
	for _, f := range list {
		if !truthy(f["dir"]) || len(flat) >= 60 {
			continue
		}
		sub, serr := d.listDir(ctx, key, stoken, strField(f, "fid"), cookie, pwd)
		if serr != "" {
			continue
		}
		for _, sf := range sub {
			n := normFile(sf)
			n.Parent = strField(f, "file_name")
			flat = append(flat, n)
		}
	}
	return &resolveResult{ShareKey: key, Stoken: stoken, Files: flat}, nil
}

func (d *Drive) listDir(ctx context.Context, key, stoken, pdir, cookie, pwd string) ([]map[string]any, string) {
	if pdir == "" {
		pdir = "0"
	}
	qs := url.Values{
		"pwd_id":        {key},
		"passcode":      {pwd},
		"stoken":        {stoken},
		"pdir_fid":      {pdir},
		"force":         {"0"},
		"_page":         {"1"},
		"_size":         {"100"},
		"_fetch_banner": {"1"},
		"_fetch_share":  {"1"},
		"_fetch_total":  {"1"},
		"entry":         {"ft"},
		"fr":            {"pc"},
		"pr":            {"UCBrowser"},
	}
	resp := d.req(ctx, http.MethodGet, d.APIBase+"/share/sharepage/detail?"+qs.Encode(),
		apiHeaders(cookie), nil, cookie)
	if resp.err != nil {
		return nil, "UC 列表接口无响应 (HTTP 0)"
	}
	j, ok := jsonObj(resp.body)
	if !ok {
		return nil, "UC 列表接口无响应 (HTTP " + itoa(resp.status) + ")"
	}
	if intField(j, "code") != 0 {
		msg := strField(j, "message")
		if msg == "" {
			msg = "未知"
		}
		return nil, "列表获取失败：" + msg
	}
	raw, _ := objField(j, "data")["list"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out, ""
}

func normFile(f map[string]any) ucFile {
	size := intField(f, "size")
	name := strField(f, "file_name")
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	return ucFile{
		Name:     name,
		Size:     size,
		SizeMB:   math.Round(float64(size)/1048576*100) / 100,
		IsDir:    isDirEntry(f),
		FID:      strField(f, "fid"),
		FIDToken: strField(f, "share_fid_token"),
		Ext:      ext,
		Updated:  strField(f, "updated_at"),
	}
}

// isDirEntry prefers the dir/file booleans, then file_type == 1.
func isDirEntry(f map[string]any) bool {
	_, hasDir := f["dir"]
	_, hasFile := f["file"]
	if hasDir || hasFile {
		return truthy(f["dir"]) && !truthy(f["file"])
	}
	return intField(f, "file_type") == 1
}

var versionRe = regexp.MustCompile(`(?i)v?(\d+(?:\.\d+){1,3}(?:[-_][A-Za-z0-9.]+)?)`)
var extRe = regexp.MustCompile(`\.[a-zA-Z0-9]{2,5}$`)

// guessNameVersion is UcDrive::guessNameVersion.
func guessNameVersion(fileName string) (name, version string) {
	base := extRe.ReplaceAllString(fileName, "")
	base = strings.NewReplacer("[", " ", "]", " ", "(", " ", ")", " ").Replace(base)
	if m := versionRe.FindStringSubmatch(base); m != nil {
		version = m[1]
	}
	name = base
	if version != "" {
		name = strings.ReplaceAll(name, "v"+version, " ")
		name = strings.ReplaceAll(name, version, " ")
	}
	name = strings.Join(strings.Fields(strings.NewReplacer("_", " ", "-", " ").Replace(name)), " ")
	name = strings.Trim(name, " -_")
	if name == "" {
		name = base
	}
	return name, version
}
