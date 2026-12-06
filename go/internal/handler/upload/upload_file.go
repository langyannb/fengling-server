package uploadhandler

import (
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) upload(c *httpapi.Ctx) error {
	if !c.User.IsAdmin() {
		return httpapi.NewError(403, "没有权限, 仅管理员可操作")
	}
	if apiErr := a.ensureS3(); apiErr != nil {
		return apiErr
	}
	// The `type` field is inside the multipart body, so the upper bound has to
	// cover the APK case before we know which limit applies.
	of, apiErr := a.openFile(c, 200<<20, "文件不能超过 200MB")
	if apiErr != nil {
		return apiErr
	}
	defer of.cleanup()

	typ := strings.ToLower(strings.TrimSpace(c.R.FormValue("type")))
	ext := filenameExt(of.header.Filename)
	if typ == "apk" {
		if ext != "apk" {
			return httpapi.BadRequest("不支持的文件类型: " + ext)
		}
		if of.header.Size > 200<<20 {
			return httpapi.BadRequest("文件不能超过 200MB")
		}
		if !apkDeclaredOK(of.header.Header.Get("Content-Type")) {
			return httpapi.BadRequest("声明类型与实际内容不符")
		}
		if err := validateAPK(of.file, of.header.Size); err != nil {
			c.Log.Warn("invalid apk", "request_id", c.RequestID, "error", err)
			return httpapi.BadRequest("这不是有效的 APK 文件")
		}
		key := objectKey("files", "apk")
		url, err := a.s3.PutStream(c.R.Context(), key, of.file, of.header.Size, "application/vnd.android.package-archive")
		if err != nil {
			c.Log.Error("s3 apk upload", "request_id", c.RequestID, "error", err)
			return httpapi.BadRequest("上传对象存储失败")
		}
		c.OK(map[string]any{"url": url, "filename": key, "size": of.header.Size})
		return nil
	}

	switch ext {
	case "jpg", "jpeg", "png", "gif", "webp":
	default:
		return httpapi.BadRequest("不支持的文件类型: " + ext)
	}
	if of.header.Size > 10<<20 {
		return httpapi.BadRequest("文件不能超过 10MB")
	}
	data, apiErr := readFileBytes(of.file, 10<<20)
	if apiErr != nil {
		return apiErr
	}
	meta, err := detectImage(data)
	if err != nil {
		return httpapi.BadRequest("这不是一张有效的图片")
	}
	if !imageExtOK(meta.Kind, ext, true) {
		return httpapi.BadRequest("不支持的文件类型: " + ext)
	}
	if !declaredImageOK(of.header.Header.Get("Content-Type"), meta.MIME) {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	out, cerr := compressImage(data, meta, 1600, 80)
	if cerr != nil {
		c.Log.Warn("upload compression failed, using original", "request_id", c.RequestID, "error", cerr)
		out = data
	}
	key := objectKey("images", extForMIME(meta.MIME))
	url, err := a.s3.Put(c.R.Context(), key, out, meta.MIME)
	if err != nil {
		c.Log.Error("s3 image upload", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("上传对象存储失败")
	}
	c.OK(map[string]any{"url": url, "filename": key, "size": len(out)})
	return nil
}

func (a *api) uploadAPK(c *httpapi.Ctx) error {
	if !c.User.IsAdmin() {
		return httpapi.NewError(403, "没有权限, 仅管理员可操作")
	}
	if apiErr := a.ensureS3(); apiErr != nil {
		return apiErr
	}
	const maxBytes = 200 << 20
	of, apiErr := a.openFile(c, maxBytes, "文件大小无效 (最大 200MB)")
	if apiErr != nil {
		return apiErr
	}
	defer of.cleanup()

	ext := filenameExt(of.header.Filename)
	if ext != "apk" {
		return httpapi.BadRequest("仅支持 .apk 文件")
	}
	if of.header.Size <= 0 || of.header.Size > maxBytes {
		return httpapi.BadRequest("文件大小无效 (最大 200MB)")
	}
	if !apkDeclaredOK(of.header.Header.Get("Content-Type")) {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	if err := validateAPK(of.file, of.header.Size); err != nil {
		c.Log.Warn("invalid apk", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("这不是有效的 APK 文件")
	}
	// Finer than PHP's apk/fengling_<Ymd_His>.apk: same-second uploads no longer
	// overwrite each other.
	key := "apk/fengling_" + time.Now().Format("20060102_150405") + "_" + randomHex(4) + ".apk"
	url, err := a.s3.PutStream(c.R.Context(), key, of.file, of.header.Size, "application/vnd.android.package-archive")
	if err != nil {
		c.Log.Error("s3 apk upload", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("上传对象存储失败 (HTTP " + strconv.Itoa(httpStatusOf(err)) + ")")
	}
	c.OK(map[string]any{"url": url, "size": of.header.Size})
	return nil
}

// httpStatusOf extracts the numeric status from our s3 error string when
// possible; it exists only to keep the PHP-compatible message shape.
func httpStatusOf(err error) int {
	s := err.Error()
	if i := strings.LastIndex(s, "HTTP "); i >= 0 {
		if n, e := strconv.Atoi(strings.TrimSpace(s[i+5:])); e == nil {
			return n
		}
	}
	return 500
}
