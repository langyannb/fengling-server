// Package auth holds primitives shared by every future domain: tokens,
// passwords, captcha rendering and the validation rules frozen in the contract.
package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// NewToken returns the 64 lowercase hex characters api.php uses
// (bin2hex(random_bytes(32))), not a JWT.
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashPassword matches password_hash(PASSWORD_DEFAULT) closely enough:
// bcrypt with cost 12, which the existing rows already use.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword returns nil when the password matches the stored hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// ValidUsername implements /^[A-Za-z0-9_]{3,20}$/.
func ValidUsername(s string) bool {
	if len(s) < 3 || len(s) > 20 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}

// ValidEmail is a conservative stand-in for filter_var(..., FILTER_VALIDATE_EMAIL).
func ValidEmail(s string) bool {
	if s == "" || len(s) > 120 || strings.ContainsAny(s, " \t\r\n<>\"") {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return false
	}
	local, domain := s[:at], s[at+1:]
	if local == "" || domain == "" || !strings.Contains(domain, ".") {
		return false
	}
	return !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

// NicknameTooLong mirrors mb_strlen($nickname) > 20.
func NicknameTooLong(s string) bool { return utf8.RuneCountInString(s) > 20 }

// BioTooLong mirrors mb_strlen($bio) > 100.
func BioTooLong(s string) bool { return utf8.RuneCountInString(s) > 100 }

// QQAvatarFromEmail mirrors qq_avatar_from_email().
func QQAvatarFromEmail(email string) string {
	email = strings.TrimSpace(email)
	at := strings.LastIndexByte(email, '@')
	if at <= 0 {
		return ""
	}
	local := email[:at]
	domain := strings.ToLower(email[at+1:])
	if domain != "qq.com" && domain != "vip.qq.com" {
		return ""
	}
	if len(local) < 5 || len(local) > 12 {
		return ""
	}
	for i := 0; i < len(local); i++ {
		if local[i] < '0' || local[i] > '9' {
			return ""
		}
	}
	return "https://q1.qlogo.cn/g?b=qq&nk=" + local + "&s=640"
}

// ErrWeakPassword is returned when the contract's 6-byte minimum is not met.
var ErrWeakPassword = errors.New("password too short")
