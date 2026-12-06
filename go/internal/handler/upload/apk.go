package uploadhandler

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
)

// validateAPK checks the ZIP container and the mandatory AndroidManifest.xml.
// It never trusts the extension alone.
func validateAPK(r io.ReaderAt, size int64) error {
	if size <= 0 {
		return errors.New("empty apk")
	}
	head := make([]byte, 4)
	if _, err := r.ReadAt(head, 0); err != nil {
		// A short file still gets read partially; only PK signatures matter.
		if len(head) < 4 {
			return errors.New("not a zip")
		}
	}
	if !bytes.HasPrefix(head, []byte("PK\x03\x04")) && !bytes.HasPrefix(head, []byte("PK\x05\x06")) {
		return errors.New("not a zip")
	}
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return err
	}
	hasManifest := false
	for _, f := range zr.File {
		name := strings.TrimPrefix(f.Name, "/")
		if name == "AndroidManifest.xml" {
			hasManifest = true
			break
		}
	}
	if !hasManifest {
		return errors.New("missing AndroidManifest.xml")
	}
	return nil
}

func apkDeclaredOK(declared string) bool {
	declared = strings.ToLower(strings.TrimSpace(declared))
	switch declared {
	case "", "application/octet-stream", "application/zip",
		"application/vnd.android.package-archive":
		return true
	}
	return false
}
