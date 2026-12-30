package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// Embeds the timezone database: the Alpine image has no system tzdata.
	_ "time/tzdata"

	"studigame/internal/auth"
	"studigame/internal/config"
	"studigame/internal/db"
	"studigame/internal/handlers"
	"studigame/internal/httpx"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(config.Load(), os.Args[1:]); err != nil {
		slog.Error("Stopped", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, args []string) (retErr error) {
	conn, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { retErr = errors.Join(retErr, conn.Close()) }()
	if len(args) > 0 {
		return admin(conn, args)
	}
	return serve(cfg, conn)
}

func serve(cfg config.Config, conn *sql.DB) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	// A context, not a shared channel: every goroutine sees the signal.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go sweep(ctx, conn)

	deps := &handlers.Deps{
		DB:       conn,
		Sessions: auth.NewSessionStore(conn),
		Mailer:   auth.NewMailer(cfg),
		Config:   cfg,
	}
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      httpx.RecoveryMiddleware(httpx.SecurityHeadersMiddleware(httpx.LimitBody(deps.Routes()))),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() {
		slog.Info("Server starting", "addr", server.Addr, "production", cfg.Production)
		failed <- server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	slog.Info("Shutting down")
	timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(timeout)
}

// sweep applies the retention rules every minute until ctx ends.
func sweep(ctx context.Context, conn *sql.DB) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run, cancel := context.WithTimeout(ctx, 10*time.Second)
			if err := db.SweepExpired(run, conn); err != nil && ctx.Err() == nil {
				slog.Error("Sweeper failed", "error", err)
			}
			cancel()
		}
	}
}
