// Command server runs the chat HTTP server.
//
// Configuration comes from the environment: DATABASE_URL (required),
// JWT_SECRET (required, at least 32 bytes), HTTP_ADDR (default ":8080"),
// RATE_LIMIT_PER_IP (default "20/15m"), RATE_LIMIT_PER_EMAIL (default "5/15m"),
// TRUSTED_PROXIES (comma-separated IPs and CIDRs, default none) and MAIL_DIR
// (default none: mails are logged; set, each is written as a JSON file there).
// Pending migrations are applied at startup.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/luiscazzullo/chat-server/internal/bootstrap"
	"github.com/luiscazzullo/chat-server/internal/platform/config"
	"github.com/luiscazzullo/chat-server/internal/platform/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	handler, err := bootstrap.New(pool, bootstrap.Secrets{JWTSecret: cfg.JWTSecret}, bootstrap.Options{
		RateLimiter:    bootstrap.NewRateLimiter(cfg.RateLimitPerIP, cfg.RateLimitPerEmail),
		TrustedProxies: cfg.TrustedProxies,
		MailDir:        cfg.MailDir,
	})
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
