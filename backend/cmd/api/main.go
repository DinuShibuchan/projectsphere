package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/beinex/projectsphere/backend/docs"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/database"
	"github.com/beinex/projectsphere/backend/internal/router"
)

// @title           ProjectSphere API
// @version         1.0
// @description     Multi-Tenant Team & Resource Management Platform REST API
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o750); err != nil {
		slog.Error("failed to create upload directory", "error", err)
		os.Exit(1)
	}

	client, db, err := database.Connect(cfg.DBDSN)
	if err != nil {
		slog.Error("failed to connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer client.Close()
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.Migrate(ctx, client); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}

	if err := database.SeedSuperAdmin(ctx, client, cfg); err != nil {
		slog.Error("super admin seed failed", "error", err)
		os.Exit(1)
	}

	engine := router.Setup(client, db, cfg)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("ProjectSphere API listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server listen error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}
	slog.Info("ProjectSphere API stopped cleanly")
}
