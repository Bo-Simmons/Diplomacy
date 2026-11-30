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

	"diplomacy/apps/backend/internal/config"
	"diplomacy/apps/backend/internal/database"
	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/httpapi"
	"diplomacy/apps/backend/internal/migrations"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	applicationConfig := config.LoadFromEnvironment()

	startupContext, stopStartupContext := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopStartupContext()

	databasePool, err := database.Open(startupContext, applicationConfig.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer databasePool.Close()

	if err := database.Ping(startupContext, databasePool); err != nil {
		logger.Error("failed to ping postgres", "error", err)
		os.Exit(1)
	}

	migrationResult, err := migrations.Apply(startupContext, databasePool)
	if err != nil {
		logger.Error("failed to apply migrations", "error", err)
		os.Exit(1)
	}

	games, err := game.NewStore(databasePool)
	if err != nil {
		logger.Error("failed to load game setup", "error", err)
		os.Exit(1)
	}
	server := httpapi.NewServer(httpapi.ServerConfig{
		Games:           games,
		HTTPAddr:        applicationConfig.HTTPAddr,
		FrontendOrigin:  applicationConfig.FrontendOrigin,
		DatabasePool:    databasePool,
		MigrationResult: migrationResult,
		Logger:          logger,
	})

	runServer(startupContext, server, logger)
}

func runServer(parentContext context.Context, server *http.Server, logger *slog.Logger) {
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("starting platform api", "addr", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-parentContext.Done():
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()

		if err := server.Shutdown(shutdownContext); err != nil {
			logger.Error("failed to shut down platform api cleanly", "error", err)
			os.Exit(1)
		}
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("platform api stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}
}
