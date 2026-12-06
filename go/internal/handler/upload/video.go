package uploadhandler

import (
	"bytes"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type videoMeta struct {
	Ext  string
	MIME string
}

func detectVideo(data []byte) (videoMeta, error) {
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		brand := strings.TrimSpace(string(data[8:12]))
		if brand == "qt" {
			return videoMeta{Ext: "mov", MIME: "video/quicktime"}, nil
		}
		return videoMeta{Ext: "mp4", MIME: "video/mp4"}, nil
	}
	if len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		head := data
		if len(head) > 256 {
			head = head[:256]
		}
		lower := bytes.ToLower(head)
		switch {
		case bytes.Contains(lower, []byte("webm")):
			return videoMeta{Ext: "webm", MIME: "video/webm"}, nil
		case bytes.Contains(lower, []byte("matroska")):
			return videoMeta{Ext: "mkv", MIME: "video/x-matroska"}, nil
		}
	}
	return videoMeta{}, errors.New("not a supported video")
}

func videoDeclaredOK(declared, mime string) bool {
	declared = strings.ToLower(strings.TrimSpace(declared))
	if declared == "" || declared == "application/octet-stream" {
		return true
	}
	switch mime {
	case "video/mp4":
		return declared == "video/mp4" || declared == "video/x-m4v" || declared == "application/mp4"
	case "video/quicktime":
		return declared == "video/quicktime"
	case "video/webm":
		return declared == "video/webm"
	case "video/x-matroska":
		return declared == "video/x-matroska" || declared == "video/webm"
	}
	return declared == mime
}

func formInt(r *http.Request, key string, def int) int {
	v := r.FormValue(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0
	}
	return n
}

// videoMetaParams mirrors video_meta_params(), including validating the
// optional metadata even when the request has no video.
func videoMetaParams(r *http.Request) (w, h, d, s int, errMsg string) {
	w, h = formInt(r, "video_w", 0), formInt(r, "video_h", 0)
	d, s = formInt(r, "video_duration", 0), formInt(r, "video_size", 0)
	if w < 0 || w > 10000 || h < 0 || h > 10000 {
		return 0, 0, 0, 0, "视频尺寸参数不合法"
	}
	if d < 0 || d > 3600 {
		return 0, 0, 0, 0, "视频时长参数不合法 (最长 60 分钟)"
	}
	if s < 0 || s > 2147483647 {
		return 0, 0, 0, 0, "视频大小参数不合法"
	}
	return w, h, d, s, ""
}
