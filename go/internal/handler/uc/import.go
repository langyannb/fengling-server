package uchandler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
	"github.com/fengling/share-server/internal/httpapi"
)

type importAPK struct {
	File        string  `json:"file"`
	SizeMB      float64 `json:"size_mb"`
	Package     string  `json:"package"`
	VersionName string  `json:"version_name"`
	VersionCode int64   `json:"version_code"`
	IconURL     string  `json:"icon_url"`
}

type importResult struct {
	Images []string   `json:"images"`
	APK    *importAPK `json:"apk"`
	Errors []string   `json:"errors"`
}

func (a *api) importFiles(c *httpapi.Ctx) error {
	ctx, cancel := context.WithTimeout(c.R.Context(), 600*time.Second)
	defer cancel()
	d := a.drive

	au, err := d.loadAuth(ctx)
	if err != nil {
		return internal(c, err)
	}
	if au.Cookie == "" {
		return httpapi.NewError(401, "UC 账号未登录，请先扫码登录")
	}
	kind := c.String("kind", "all")
	raw, rerr := d.resolve(ctx, c.String("url", ""), c.String("pwd", ""))
	if rerr != nil {
		if rerr.code == 500 {
			return internal(c, errors.New(rerr.msg))
		}
		code := 502
		if rerr.code == 401 {
			code = 401
		}
		return httpapi.NewError(code, rerr.msg)
	}

	res := importResult{Images: []string{}, Errors: []string{}}
	cookie := au.Cookie

	if kind == "images" || kind == "all" {
		for _, f := range raw.Files {
			if f.IsDir || !isImageExt(f.Ext) {
				continue
			}
			if len(res.Images) >= 15 {
				break
			}
			data, derr := d.downloadToTmp(ctx, raw.ShareKey, raw.Stoken, f.FID, f.FIDToken, cookie)
			if derr != nil || len(data) == 0 {
				res.Errors = append(res.Errors, "下载失败: "+f.Name)
				continue
			}
			ext := f.Ext
			if ext == "jpeg" {
				ext = "jpg"
			}
			out := data
			if info, ierr := uploadhandler.InspectImage(data); ierr == nil {
				if compressed, cerr := uploadhandler.CompressImage(data, info, 1600, 82); cerr == nil {
					out = compressed
				}
			}
			mime := "image/" + ext
			if ext == "jpg" {
				mime = "image/jpeg"
			}
			url, uerr := d.put(ctx, uploadhandler.NewObjectKey("screenshots", ext), out, mime)
			if uerr != nil {
				res.Errors = append(res.Errors, "上传失败: "+f.Name)
				continue
			}
			res.Images = append(res.Images, url)
		}
	}

	if kind == "apk" || kind == "all" {
		var apk *ucFile
		for i := range raw.Files {
			f := &raw.Files[i]
			if f.IsDir || f.Ext != "apk" {
				continue
			}
			if apk == nil || f.Size > apk.Size {
				apk = f
			}
		}
		if apk == nil {
			res.Errors = append(res.Errors, "分享里没有 apk 文件")
		} else if data, derr := d.downloadToTmp(ctx, raw.ShareKey, raw.Stoken, apk.FID, apk.FIDToken, cookie); derr != nil || len(data) == 0 {
			res.Errors = append(res.Errors, "安装包下载失败（可能超过服务器限制）")
		} else {
			p := parseAPK(data)
			iconURL := ""
			if len(p.IconData) > 0 {
				ext := p.IconExt
				if ext != "png" && ext != "webp" && ext != "jpg" {
					ext = "png"
				}
				iconRaw := p.IconData
				if info, ierr := uploadhandler.InspectImage(p.IconData); ierr == nil {
					if compressed, cerr := uploadhandler.CompressImage(p.IconData, info, 512, 90); cerr == nil {
						iconRaw = compressed
					}
				}
				mime := "image/" + ext
				if ext == "jpg" {
					mime = "image/jpeg"
				}
				if url, uerr := d.put(ctx, uploadhandler.NewObjectKey("icons", ext), iconRaw, mime); uerr == nil {
					iconURL = url
				} else {
					res.Errors = append(res.Errors, "图标上传失败, 请手动上传图标")
				}
			} else {
				res.Errors = append(res.Errors, "未能从安装包中提取到图标 (资源可能被混淆), 请手动上传")
			}
			res.APK = &importAPK{
				File: apk.Name, SizeMB: apk.SizeMB, Package: p.Package,
				VersionName: p.VersionName, VersionCode: p.VersionCode, IconURL: iconURL,
			}
			if p.Error != "" {
				res.Errors = append(res.Errors, p.Error)
			}
		}
	}

	c.OK(res)
	return nil
}

func isImageExt(ext string) bool {
	switch ext {
	case "jpg", "jpeg", "png", "webp", "gif":
		return true
	}
	return false
}

func (d *Drive) put(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	if d.upload == nil {
		return "", errUploadNotConfigured
	}
	return d.upload(ctx, key, data, contentType)
}

// downloadURL asks UC for the direct OSS link of one share file.
func (d *Drive) downloadURL(ctx context.Context, key, stoken, fid, fidToken, cookie string) (string, error) {
	resp := d.req(ctx, http.MethodPost,
		d.APIBase+"/file/download?entry=ft&fr=pc&pr=UCBrowser",
		apiHeaders(cookie),
		jsonBody(map[string]any{
			"fids":       []string{fid},
			"pwd_id":     key,
			"stoken":     stoken,
			"fids_token": []string{fidToken},
		}), cookie)
	if resp.err != nil {
		return "", resp.err
	}
	j, ok := jsonObj(resp.body)
	if !ok || intField(j, "code") != 0 {
		return "", errors.New("uc: download url missing")
	}
	raw, _ := j["data"].([]any)
	if len(raw) == 0 {
		return "", errors.New("uc: download url missing")
	}
	first, _ := raw[0].(map[string]any)
	return strField(first, "download_url"), nil
}

// refreshPuus keeps __puus fresh; the OSS link rejects requests without it.
func (d *Drive) refreshPuus(ctx context.Context, cookie string) string {
	resp := d.req(ctx, http.MethodGet,
		d.APIBase+"/auth/pc/flush?pr=UCBrowser&fr=pc&entry=ft",
		apiHeaders(cookie), nil, cookie)
	if resp.err != nil || len(resp.setCookie) == 0 {
		return cookie
	}
	puus := ""
	for _, c := range resp.setCookie {
		if c.Name == "__puus" {
			puus = c.Value
			break
		}
	}
	if puus == "" {
		return cookie
	}
	jar := cookieJar{}
	for _, part := range strings.Split(cookie, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if i := strings.Index(part, "="); i > 0 {
			jar[part[:i]] = part[i+1:]
		}
	}
	jar["__puus"] = puus
	return jar.String()
}

func (d *Drive) downloadToTmp(ctx context.Context, key, stoken, fid, fidToken, cookie string) ([]byte, error) {
	cookie = d.refreshPuus(ctx, cookie)
	dl, err := d.downloadURL(ctx, key, stoken, fid, fidToken, cookie)
	if err != nil || dl == "" {
		return nil, errors.New("uc: no download url")
	}
	resp, err := d.Client.Do(ctx, http.MethodGet, dl, map[string]string{
		"user-agent": ucUserAgent,
		"referer":    "https://drive.uc.cn/",
		"cookie":     cookie,
	}, nil)
	if err != nil {
		return nil, err
	}
	if resp.Status < 200 || resp.Status >= 300 || len(resp.Body) == 0 {
		return nil, errors.New("uc: download failed")
	}
	return resp.Body, nil
}
