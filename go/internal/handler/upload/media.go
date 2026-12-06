package uploadhandler

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

type imageMeta struct {
	Kind   string // jpeg | png | gif | webp
	MIME   string
	Width  int
	Height int
}

func detectImage(data []byte) (imageMeta, error) {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return imageMeta{}, err
		}
		return imageMeta{Kind: "jpeg", MIME: "image/jpeg", Width: cfg.Width, Height: cfg.Height}, nil
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return imageMeta{}, err
		}
		return imageMeta{Kind: "png", MIME: "image/png", Width: cfg.Width, Height: cfg.Height}, nil
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		cfg, err := gif.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return imageMeta{}, err
		}
		return imageMeta{Kind: "gif", MIME: "image/gif", Width: cfg.Width, Height: cfg.Height}, nil
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		cfg, err := webp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return imageMeta{}, err
		}
		return imageMeta{Kind: "webp", MIME: "image/webp", Width: cfg.Width, Height: cfg.Height}, nil
	}
	return imageMeta{}, errors.New("not an image")
}

// compressImage mirrors compress_image(): skip huge pixel counts, scale to
// maxWidth, re-encode jpeg/png. WebP has no stdlib/x-image encoder and GIF
// animation would be lost, so those two keep the original bytes.
func compressImage(data []byte, meta imageMeta, maxWidth, quality int) ([]byte, error) {
	if meta.Width <= 0 || meta.Height <= 0 || int64(meta.Width)*int64(meta.Height) > 60_000_000 {
		return data, nil
	}
	if meta.Kind == "webp" || meta.Kind == "gif" {
		return data, nil
	}
	var (
		img image.Image
		err error
	)
	switch meta.Kind {
	case "jpeg":
		img, err = jpeg.Decode(bytes.NewReader(data))
	case "png":
		img, err = png.Decode(bytes.NewReader(data))
	default:
		return data, nil
	}
	if err != nil {
		return data, err
	}
	if meta.Width > maxWidth {
		h := int(float64(meta.Height) * float64(maxWidth) / float64(meta.Width))
		if h < 1 {
			h = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, maxWidth, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = dst
	}
	var out bytes.Buffer
	switch meta.Kind {
	case "jpeg":
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: quality})
	case "png":
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		err = enc.Encode(&out, img)
	}
	if err != nil || out.Len() == 0 {
		return data, err
	}
	return out.Bytes(), nil
}

func imageExtOK(kind, ext string, allowGif bool) bool {
	switch kind {
	case "jpeg":
		return ext == "jpg" || ext == "jpeg"
	case "png":
		return ext == "png"
	case "gif":
		return allowGif && ext == "gif"
	case "webp":
		return ext == "webp"
	}
	return false
}

// MediaInfo is the exported view of a detected image (used by the admin group
// icon upload, which shares this validation).
type MediaInfo struct {
	Kind   string
	MIME   string
	Width  int
	Height int
}

func InspectImage(data []byte) (MediaInfo, error) {
	meta, err := detectImage(data)
	if err != nil {
		return MediaInfo{}, err
	}
	return MediaInfo{Kind: meta.Kind, MIME: meta.MIME, Width: meta.Width, Height: meta.Height}, nil
}

func CompressImage(data []byte, info MediaInfo, maxWidth, quality int) ([]byte, error) {
	return compressImage(data, imageMeta{Kind: info.Kind, MIME: info.MIME, Width: info.Width, Height: info.Height}, maxWidth, quality)
}

func ImageExtension(mime string) string { return extForMIME(mime) }

func NewObjectKey(dir, ext string) string { return objectKey(dir, ext) }
