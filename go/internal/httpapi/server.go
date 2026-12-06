package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/fengling/share-server/internal/config"
	"github.com/fengling/share-server/internal/store"
)

// Server is the single /api.php entry point. Every action goes through one
// registry lookup; there is no per-action route or switch.
type Server struct {
	cfg     *config.Config
	store   store.Store
	reg     *Registry
	log     *slog.Logger
	limiter *ipLimiter
}

// New wires the server. A nil logger gets a discard logger.
func New(cfg *config.Config, st store.Store, reg *Registry, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Server{
		cfg:     cfg,
		store:   st,
		reg:     reg,
		log:     logger,
		limiter: newIPLimiter(cfg.RateLimitPerMinute),
	}
}

// ServeHTTP handles every request, including panics.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	start := time.Now()
	requestID := s.requestID(r)
	rec.Header().Set("X-Request-Id", requestID)
	ip := s.clientIP(r)

	defer func() {
		if v := recover(); v != nil {
			s.log.Error("panic", "request_id", requestID, "path", r.URL.Path, "panic", v)
			if !rec.wrote {
				writeError(rec, NewError(500, "服务器错误"))
			}
		}
		s.log.Info("request",
			"request_id", requestID,
			"method", r.Method,
			"action", r.URL.Query().Get("action"),
			"status", rec.status,
			"bytes", rec.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", ip,
		)
	}()

	if s.handleCORS(rec, r) {
		return
	}
	if !s.limiter.allow(ip) {
		writeError(rec, NewError(429, "请求过于频繁, 请稍后再试"))
		return
	}

	params := newParams(r)
	action := r.URL.Query().Get("action")
	a := s.reg.Get(action)
	if a == nil {
		writeError(rec, NewError(404, "未知操作: "+action))
		return
	}

	ctx := &Ctx{
		W:         rec,
		R:         r,
		Params:    params,
		Store:     s.store,
		RequestID: requestID,
		IP:        ip,
		Log:       s.log,
	}

	if err := s.authenticate(ctx, a); err != nil {
		writeError(rec, err)
		return
	}

	if !a.Implemented {
		// Registered from OpenAPI but no Go handler yet. Auth runs first so
		// admin actions still answer 401/403 instead of leaking existence.
		writeError(rec, NewError(501, "接口未实现: "+a.Name))
		return
	}

	err := a.Handler(ctx)
	if err == nil {
		if !ctx.wrote {
			writeError(rec, NewError(500, "服务器错误: handler 未返回数据"))
		}
		return
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if !ctx.wrote {
			writeError(rec, apiErr)
		}
		return
	}
	s.log.Error("handler error", "request_id", requestID, "action", action, "error", err)
	if !ctx.wrote {
		writeError(rec, NewError(500, "服务器错误"))
	}
}

func (s *Server) authenticate(ctx *Ctx, a *Action) *APIError {
	token := extractToken(ctx.R, ctx.Params)
	if a.Admin {
		if token == "" {
			return NewError(401, "未登录")
		}
		u, err := s.store.FindUserByToken(ctx.R.Context(), token)
		if errors.Is(err, store.ErrNotFound) {
			return NewError(401, "登录已失效")
		}
		if err != nil {
			s.log.Error("auth lookup", "request_id", ctx.RequestID, "error", err)
			return NewError(500, "服务器错误")
		}
		if !u.IsAdmin() {
			return NewError(403, "没有权限, 仅管理员可操作")
		}
		ctx.User, ctx.Token = u, token
		return nil
	}
	switch a.Auth {
	case AuthRequired:
		if token == "" {
			return NewError(401, "登录已失效")
		}
		u, err := s.store.FindUserByToken(ctx.R.Context(), token)
		if errors.Is(err, store.ErrNotFound) {
			return NewError(401, "登录已失效")
		}
		if err != nil {
			s.log.Error("auth lookup", "request_id", ctx.RequestID, "error", err)
			return NewError(500, "服务器错误")
		}
		ctx.User, ctx.Token = u, token
	case AuthOptional:
		if token == "" {
			return nil
		}
		u, err := s.store.FindUserByToken(ctx.R.Context(), token)
		if err == nil {
			ctx.User, ctx.Token = u, token
		} else if !errors.Is(err, store.ErrNotFound) {
			s.log.Error("optional auth lookup", "request_id", ctx.RequestID, "error", err)
		}
	}
	return nil
}

// extractToken prefers Authorization: Bearer, then ?token/body token, matching
// current_user()/require_admin() in api.php.
func extractToken(r *http.Request, p *Params) string {
	h := r.Header.Get("Authorization")
	if len(h) >= 7 && strings.EqualFold(h[:7], "bearer ") {
		if t := strings.TrimSpace(h[7:]); t != "" {
			return t
		}
	}
	return p.String("token", "")
}

func (s *Server) handleCORS(w http.ResponseWriter, r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" && len(s.cfg.CORSOrigins) > 0 {
		for _, allowed := range s.cfg.CORSOrigins {
			if allowed == "*" || allowed == origin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-Id")
				w.Header().Set("Access-Control-Max-Age", "600")
				break
			}
		}
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func (s *Server) requestID(r *http.Request) string {
	if id := r.Header.Get("X-Request-Id"); validRequestID(id) {
		return id
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "req-unknown"
	}
	return hex.EncodeToString(b)
}

func validRequestID(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}

func (s *Server) clientIP(r *http.Request) string {
	ip := ""
	if s.cfg.ClientIPHeader != "" {
		ip = r.Header.Get(s.cfg.ClientIPHeader)
	}
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = r.RemoteAddr
		}
	}
	if i := strings.IndexByte(ip, ','); i >= 0 {
		ip = strings.TrimSpace(ip[:i])
	}
	if len(ip) > 45 {
		ip = ip[:45]
	}
	return ip
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.wrote {
		return
	}
	r.status = code
	r.wrote = true
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if !r.wrote {
		r.wrote = true
	}
	n, err := r.ResponseWriter.Write(p)
	r.bytes += n
	return n, err
}

type ipWindow struct {
	start time.Time
	count int
}

type ipLimiter struct {
	limit int
	mu    sync.Mutex
	m     map[string]*ipWindow
	now   func() time.Time
}

func newIPLimiter(limit int) *ipLimiter {
	return &ipLimiter{limit: limit, m: make(map[string]*ipWindow), now: time.Now}
}

func (l *ipLimiter) allow(ip string) bool {
	if l.limit <= 0 {
		return true
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.m[ip]
	if w == nil || now.Sub(w.start) >= time.Minute {
		if len(l.m) > 10000 {
			for k, old := range l.m {
				if now.Sub(old.start) >= 2*time.Minute {
					delete(l.m, k)
				}
			}
		}
		l.m[ip] = &ipWindow{start: now, count: 1}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}
