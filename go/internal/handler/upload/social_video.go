package uploadhandler

import (
	"strconv"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) socialVideo(c *httpapi.Ctx) error {
	if apiErr := a.ensureS3(); apiErr != nil {
		return apiErr
	}
	vcfg, err := a.videoConfig(c)
	if err != nil {
		return internal(c, err)
	}
	if vcfg.Enabled != 1 {
		return httpapi.BadRequest("视频消息功能未开启")
	}
	maxBytes := int64(vcfg.MaxMB) << 20
	of, apiErr := a.openFile(c, maxBytes, "视频不能超过 "+strconv.Itoa(vcfg.MaxMB)+"MB")
	if apiErr != nil {
		return apiErr
	}
	defer of.cleanup()

	ext := filenameExt(of.header.Filename)
	switch ext {
	case "mp4", "mov", "mkv", "webm":
	default:
		return httpapi.BadRequest("只支持 mp4 / mov / mkv / webm 视频")
	}
	head := make([]byte, 256)
	n, _ := of.file.ReadAt(head, 0)
	if n == 0 {
		return httpapi.BadRequest("读取文件失败")
	}
	meta, err := detectVideo(head[:n])
	if err != nil {
		return httpapi.BadRequest("只支持 mp4 / mov / mkv / webm 视频")
	}
	if meta.Ext != ext {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	if !videoDeclaredOK(of.header.Header.Get("Content-Type"), meta.MIME) {
		return httpapi.BadRequest("声明类型与实际内容不符")
	}
	w, h, d, _, errMsg := videoMetaParams(c.R)
	if errMsg != "" {
		return httpapi.BadRequest(errMsg)
	}
	key := objectKey("chat", meta.Ext)
	url, err := a.s3.PutStream(c.R.Context(), key, of.file, of.header.Size, meta.MIME)
	if err != nil {
		c.Log.Error("s3 video upload", "request_id", c.RequestID, "error", err)
		return httpapi.BadRequest("上传失败, 请稍后重试")
	}
	c.OK(map[string]any{
		"url": url, "size": of.header.Size, "width": w, "height": h,
		"duration": d, "cleaned": 0,
	})
	return nil
}
