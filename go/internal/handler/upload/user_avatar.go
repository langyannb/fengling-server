package uploadhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) userAvatar(c *httpapi.Ctx) error {
	if apiErr := a.ensureS3(); apiErr != nil {
		return apiErr
	}
	const maxBytes = 10 << 20
	of, apiErr := a.openFile(c, maxBytes, "头像不能超过 10MB")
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
	if !imageExtOK(meta.Kind, ext, true) {
		return httpapi.BadRequest("只支持 jpg / png / gif / webp 图片")
	}
	if !declaredImageOK(of.header.Header.Get("Content-Type"), meta.MIME) {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	out, cerr := compressImage(data, meta, 512, 90)
	if cerr != nil {
		c.Log.Warn("avatar compression failed, using original", "request_id", c.RequestID, "error", cerr)
		out = data
	}
	key := objectKey("avatars", extForMIME(meta.MIME))
	url, err := a.s3.Put(c.R.Context(), key, out, meta.MIME)
	if err != nil {
		c.Log.Error("s3 avatar upload", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("上传失败, 请稍后重试")
	}
	if err := a.profile.UpdateUserProfile(c.R.Context(), c.User.ID, nil, nil, &url); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"url": url})
	return nil
}
