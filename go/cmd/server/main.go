package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/fengling/share-server/internal/config"
	accounthandler "github.com/fengling/share-server/internal/handler/account"
	adminhandler "github.com/fengling/share-server/internal/handler/admin"
	adminlotteryhandler "github.com/fengling/share-server/internal/handler/adminlottery"
	adminusershandler "github.com/fengling/share-server/internal/handler/adminusers"
	adminvideohandler "github.com/fengling/share-server/internal/handler/adminvideo"
	authhandler "github.com/fengling/share-server/internal/handler/auth"
	contenthandler "github.com/fengling/share-server/internal/handler/content"
	contentwritehandler "github.com/fengling/share-server/internal/handler/contentwrite"
	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
	notificationhandler "github.com/fengling/share-server/internal/handler/notification"
	playerhandler "github.com/fengling/share-server/internal/handler/player"
	pmhandler "github.com/fengling/share-server/internal/handler/pm"
	"github.com/fengling/share-server/internal/handler/realtime"
	socialhandler "github.com/fengling/share-server/internal/handler/social"
	uchandler "github.com/fengling/share-server/internal/handler/uc"
	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/mailer"
	"github.com/fengling/share-server/internal/notify"
	s3store "github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

// version is stamped at build time: -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)}))
	slog.SetDefault(logger)

	st, closeStore, err := openStore(cfg, logger)
	if err != nil {
		logger.Error("store", "error", err)
		os.Exit(1)
	}
	defer closeStore()

	reg := httpapi.NewRegistry()
	mail := &mailer.Mailer{
		Host: cfg.SMTPHost,
		Port: cfg.SMTPPort,
		User: cfg.SMTPUser,
		Pass: cfg.SMTPPass,
		From: cfg.SMTPFrom,
	}
	authhandler.Register(reg, mail)
	realtime.Register(reg, cfg.WSURL)
	contenthandler.Register(reg, st)
	contentwritehandler.Register(reg, st)
	playerhandler.Register(reg, st)
	accounthandler.Register(reg, st, mail)
	wsNotify := notify.New(cfg.NotifyURL, cfg.NotifyToken, logger)
	if wsNotify == nil {
		logger.Warn("ws notify disabled: FENGLING_WS_NOTIFY_URL or FENGLING_WS_NOTIFY_TOKEN is empty")
	}
	socialhandler.Register(reg, st, wsNotify, cfg.S3PublicURL)
	pmhandler.Register(reg, st, wsNotify, cfg.S3PublicURL)
	lotteryhandler.Register(reg, st)
	notificationhandler.Register(reg, st)
	s3client := s3store.New(s3store.Config{
		Endpoint: cfg.S3Endpoint, Bucket: cfg.S3Bucket, Region: cfg.S3Region,
		AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, PublicURL: cfg.S3PublicURL,
	})
	if miss := s3client.Config().Missing(); len(miss) > 0 {
		logger.Warn("object storage not configured: uploads will answer 500", "missing", miss)
	}
	uploadhandler.Register(reg, st, s3client)
	uchandler.Register(reg, st, s3client)
	adminhandler.Register(reg, st, s3client)
	adminlotteryhandler.Register(reg, st)
	adminusershandler.Register(reg, st)
	adminvideohandler.Register(reg, st, s3client)

	implemented, total := reg.Stats()
	logger.Info("action registry", "implemented", implemented, "total", total,
		"unimplemented", reg.Unimplemented())

	api := httpapi.New(cfg, st, reg, logger)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"version":%q}`, version)
	})
	mux.Handle("/", api)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		logger.Info("fengling-api listening", "addr", cfg.Addr, "store", cfg.Store)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	logger.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func openStore(cfg *config.Config, logger *slog.Logger) (store.Store, func(), error) {
	if cfg.Store == "mysql" {
		my, err := store.OpenMySQL(cfg.DSN)
		if err != nil {
			return nil, nil, err
		}
		return my, func() { _ = my.Close() }, nil
	}
	logger.Warn("using in-memory store: no persistence, MySQL is not connected")
	return store.NewMemory(), func() {}, nil
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
