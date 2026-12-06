package uploadhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) socialImage(c *httpapi.Ctx) error {
	if apiErr := a.ensureS3(); apiErr != nil {
		return apiErr
	}
	const maxBytes = 10 << 20
	of, apiErr := a.openFile(c, maxBytes, "图片不能超过 10MB")
	if apiErr != nil {
		return apiErr
	}
	defer of.cleanup()

	data, apiErr := readFileBytes(of.file, maxBytes)
	if apiErr != nil {
		return apiErr
	}
	meta, err := detectImage(data)
	if err != nil {
		return httpapi.BadRequest("这不是一张有效的图片")
	}
	ext := filenameExt(of.header.Filename)
	if !imageExtOK(meta.Kind, ext, false) {
		return httpapi.BadRequest("只支持 jpg / png / webp 图片")
	}
	if !declaredImageOK(of.header.Header.Get("Content-Type"), meta.MIME) {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	out, cerr := compressImage(data, meta, 1600, 82)
	if cerr != nil {
		c.Log.Warn("chat image compression failed, using original", "request_id", c.RequestID, "error", cerr)
		out = data
	}
	key := objectKey("chat", extForMIME(meta.MIME))
	url, err := a.s3.Put(c.R.Context(), key, out, meta.MIME)
	if err != nil {
		c.Log.Error("s3 chat image upload", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("上传失败, 请稍后重试")
	}
	c.OK(map[string]any{"url": url, "width": meta.Width, "height": meta.Height})
	return nil
}
