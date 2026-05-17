package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoolawrence/tark-workflow-server/internal/config"
	tarkgithub "github.com/hoolawrence/tark-workflow-server/internal/github"
	"github.com/hoolawrence/tark-workflow-server/internal/httpapi"
	"github.com/hoolawrence/tark-workflow-server/internal/tasks"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("create postgres pool", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	store := tasks.NewPostgresStore(db)
	if err := store.EnsureSchema(ctx); err != nil {
		logger.Error("ensure database schema", "error", err)
		os.Exit(1)
	}

	issueCreator := tarkgithub.NewIssueCreator(cfg.GitHub)
	service := tasks.NewService(store, issueCreator)
	server := httpapi.NewServer(service, cfg, logger)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("starting Tark workflow server", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
