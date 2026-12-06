package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/fengling/share-server/internal/store"
)

// Ctx is what a domain handler receives. It exposes the PHP-compatible
// parameter bag and the already-authenticated user; nothing else.
type Ctx struct {
	W         http.ResponseWriter
	R         *http.Request
	Params    *Params
	Store     store.Store
	User      *store.User // nil for anonymous or optional-auth requests
	Token     string
	RequestID string
	IP        string
	Log       *slog.Logger

	wrote bool
}

// OK writes the success envelope. msg is always "", as json_out() defaults to.
func (c *Ctx) OK(data any) {
	writeOK(c.W, data)
	c.wrote = true
}

// OKCached writes the success envelope with a non-empty msg and a Cache-Control
// header, matching json_out($data, 0, $msg, $cacheSeconds).
func (c *Ctx) OKCached(data any, msg string, cacheSeconds int) {
	if cacheSeconds > 0 {
		c.W.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(cacheSeconds))
	}
	writeJSON(c.W, http.StatusOK, okEnvelope{Code: 0, Msg: msg, Data: data})
	c.wrote = true
}

// Has reports whether the client submitted key.
func (c *Ctx) Has(key string) bool { return c.Params.Has(key) }

// String returns key, or def when absent.
func (c *Ctx) String(key, def string) string { return c.Params.String(key, def) }

// Int returns key as int, or def when absent/invalid.
func (c *Ctx) Int(key string, def int) int { return c.Params.Int(key, def) }

// Int64 returns key as int64, or def when absent/invalid.
func (c *Ctx) Int64(key string, def int64) int64 { return c.Params.Int64(key, def) }
