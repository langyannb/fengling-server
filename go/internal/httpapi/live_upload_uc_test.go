package httpapi_test

// Upload actions against a local S3 stand-in (the signed PUT only needs a 200),
// plus the UC actions that work offline and the deprecated stream action.

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"testing"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tinyAPK(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("<manifest/>")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLiveUploadAndUC(t *testing.T) {
	env := openLiveEnv(t)
	pngBytes := tinyPNG(t)

	t.Run("upload", func(t *testing.T) {
		var d struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
			Size     int    `json:"size"`
		}
		dataAs(t, "upload", env.doMultipart(t, "upload", env.adminToken, "pic.png", "image/png", pngBytes,
			map[string]string{"type": "image"}).expectOK(t, "upload"), &d)
		if d.URL == "" || d.Filename == "" || d.Size == 0 {
			t.Fatalf("upload: %+v", d)
		}
		env.doMultipart(t, "upload", env.userToken, "pic.png", "image/png", pngBytes, nil).
			expectErr(t, "upload", http.StatusForbidden, 403)
	})

	t.Run("upload_apk", func(t *testing.T) {
		var d struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
		}
		dataAs(t, "upload_apk", env.doMultipart(t, "upload_apk", env.adminToken, "app.apk",
			"application/vnd.android.package-archive", tinyAPK(t), nil).expectOK(t, "upload_apk"), &d)
		if d.URL == "" {
			t.Fatalf("upload_apk: %+v", d)
		}
		env.doMultipart(t, "upload_apk", env.adminToken, "app.apk", "text/plain", []byte("x"), nil).
			expectErr(t, "upload_apk", http.StatusBadRequest, 1)
	})

	t.Run("user_avatar", func(t *testing.T) {
		var d struct {
			URL string `json:"url"`
		}
		dataAs(t, "user_avatar", env.doMultipart(t, "user_avatar", env.userToken, "a.png", "image/png", pngBytes, nil).
			expectOK(t, "user_avatar"), &d)
		if d.URL == "" {
			t.Fatalf("user_avatar: %+v", d)
		}
		if got := mustScalarString(t, env.db, "SELECT avatar FROM users WHERE id=2"); got != d.URL {
			t.Fatalf("users.avatar = %q, want %q", got, d.URL)
		}
	})

	t.Run("social_image_upload", func(t *testing.T) {
		var d struct {
			URL    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		}
		dataAs(t, "social_image_upload", env.doMultipart(t, "social_image_upload", env.userToken,
			"a.png", "image/png", pngBytes, nil).expectOK(t, "social_image_upload"), &d)
		if d.URL == "" || d.Width != 2 || d.Height != 2 {
			t.Fatalf("social_image_upload: %+v", d)
		}
	})

	t.Run("social_video_upload", func(t *testing.T) {
		mp4 := append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, bytes.Repeat([]byte{0}, 64)...)
		var d struct {
			URL      string `json:"url"`
			Size     int64  `json:"size"`
			Width    int    `json:"width"`
			Height   int    `json:"height"`
			Duration int    `json:"duration"`
			Cleaned  int    `json:"cleaned"`
		}
		dataAs(t, "social_video_upload", env.doMultipart(t, "social_video_upload", env.userToken,
			"v.mp4", "video/mp4", mp4,
			map[string]string{"video_w": "640", "video_h": "360", "video_duration": "12"}).
			expectOK(t, "social_video_upload"), &d)
		if d.URL == "" || d.Size != int64(len(mp4)) || d.Width != 640 || d.Height != 360 || d.Duration != 12 {
			t.Fatalf("social_video_upload: %+v", d)
		}
	})

	t.Run("uc", func(t *testing.T) {
		var st map[string]any
		dataAs(t, "uc_status", env.do(t, "GET", "uc_status", "", "", env.adminToken).expectOK(t, "uc_status"), &st)
		if st["logged_in"] != false {
			t.Fatalf("uc_status: %v", st)
		}
		env.do(t, "POST", "uc_logout", "", `{}`, env.adminToken).expectOK(t, "uc_logout")
		env.do(t, "POST", "uc_cookie_set", "", `{}`, env.adminToken).
			expectErr(t, "uc_cookie_set", http.StatusBadRequest, 400)
		env.do(t, "POST", "uc_import", "", `{}`, env.adminToken).
			expectErr(t, "uc_import", http.StatusUnauthorized, 401)
		env.do(t, "POST", "uc_qr_poll", "", `{}`, env.adminToken).
			expectErr(t, "uc_qr_poll", http.StatusBadRequest, 400)
		env.do(t, "POST", "uc_resolve", "", `{}`, env.adminToken).
			expectErr(t, "uc_resolve", http.StatusUnauthorized, 401)
		// uc_qr_create is the one action that always calls UC's CAS endpoint;
		// it is skipped here and reported as not covered (network dependency).
	})

	t.Run("stream", func(t *testing.T) {
		rec := env.do(t, "GET", "stream", "", "", "")
		if rec.status != http.StatusGone || rec.env.Code != 410 {
			t.Fatalf("stream: status %d code %d body %s", rec.status, rec.env.Code, rec.body)
		}
	})
}
