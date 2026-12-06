package auth

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func TestNewTokenIs64Hex(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 64 {
		t.Fatalf("len %d", len(token))
	}
	if _, err := hex.DecodeString(token); err != nil {
		t.Fatalf("not hex: %v", err)
	}
}

func TestValidators(t *testing.T) {
	if !ValidUsername("abc_123") || ValidUsername("ab") || ValidUsername("bad-name") || ValidUsername(strings.Repeat("a", 21)) {
		t.Fatal("username rule mismatch")
	}
	if !ValidEmail("a@b.cn") || ValidEmail("a@b") || ValidEmail("a b@c.cn") || ValidEmail("") {
		t.Fatal("email rule mismatch")
	}
	if NicknameTooLong(strings.Repeat("字", 20)) || !NicknameTooLong(strings.Repeat("字", 21)) {
		t.Fatal("nickname rule mismatch")
	}
}

func TestQQAvatar(t *testing.T) {
	if got := QQAvatarFromEmail("123456@qq.com"); got != "https://q1.qlogo.cn/g?b=qq&nk=123456&s=640" {
		t.Fatalf("got %q", got)
	}
	if got := QQAvatarFromEmail("abc@qq.com"); got != "" {
		t.Fatalf("non-numeric QQ should be empty, got %q", got)
	}
	if got := QQAvatarFromEmail("123456@example.com"); got != "" {
		t.Fatalf("non-QQ domain should be empty, got %q", got)
	}
}

func TestCaptchaPNG(t *testing.T) {
	png, err := CaptchaPNG("A3K9")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("not a PNG: %x", png[:8])
	}
	if len(png) < 500 {
		t.Fatalf("PNG suspiciously small: %d bytes", len(png))
	}
	if code := NewCaptchaCode(); len(code) != 4 {
		t.Fatalf("code %q", code)
	}
}

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("secret1")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "secret1") || CheckPassword(hash, "wrong") {
		t.Fatal("bcrypt round trip failed")
	}
}
