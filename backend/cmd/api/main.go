package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"rolldex/backend/internal/auth"
	"rolldex/backend/internal/catalog"
	"rolldex/backend/internal/config"
	"rolldex/backend/internal/database"
	"rolldex/backend/internal/gameplan"
	"rolldex/backend/internal/server"
	"rolldex/backend/internal/training"
	"rolldex/backend/pkg/cache"
	"rolldex/backend/pkg/token"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file found, reading from environment")
	}
	if err := run(); err != nil {
		slog.Error("application error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logLevel := slog.LevelInfo
	if cfg.IsDevelopment() {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})))

	ctx := context.Background()

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	// Shared
	tokens := token.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL)
	appCache := cache.NewInMemory()

	// Auth
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, tokens)
	authHandler := auth.NewHandler(authService)

	// Catalog
	catalogRepo := catalog.NewRepository(db)
	catalogService := catalog.NewService(catalogRepo, appCache)
	catalogHandler := catalog.NewHandler(catalogService)

	// Training
	trainingRepo := training.NewRepository(db)
	trainingService := training.NewService(trainingRepo)
	trainingHandler := training.NewHandler(trainingService)

	// Gameplan
	gameplanRepo := gameplan.NewRepository(db)
	gameplanService := gameplan.NewService(gameplanRepo)
	gameplanHandler := gameplan.NewHandler(gameplanService)

	srv := server.New(server.Dependencies{
		AuthHandler:     authHandler,
		CatalogHandler:  catalogHandler,
		TrainingHandler: trainingHandler,
		GameplanHandler: gameplanHandler,
		Tokens:          tokens,
		Cfg:             cfg,
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	srvErr := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErr <- err
		}
	}()

	select {
	case err := <-srvErr:
		return err
	case <-quit:
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
