// Package accounthandler implements the signed-in account actions and the
// public user profile: user_update, user_password, user_profile,
// email_verify_send, email_verify.
package accounthandler

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

// CodeSender delivers email verification codes (mailer.Mailer in production).
type CodeSender interface {
	SendCode(to, code, purpose string) error
}

type api struct {
	store   store.Store
	profile store.ProfileStore
	sender  CodeSender
}

// Register attaches the five account actions. The store passed by main always
// implements ProfileStore; panic at startup if a future store does not.
func Register(r *httpapi.Registry, st store.Store, sender CodeSender) {
	ps, ok := st.(store.ProfileStore)
	if !ok {
		panic("store does not implement store.ProfileStore")
	}
	a := &api{store: st, profile: ps, sender: sender}
	r.Register("user_update", a.userUpdate)
	r.Register("user_password", a.userPassword)
	r.Register("user_profile", a.userProfile)
	r.Register("email_verify_send", a.emailVerifySend)
	r.Register("email_verify", a.emailVerify)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func hasHTTPPrefix(s string) bool {
	lower := strings.ToLower(s)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func sixDigits() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
