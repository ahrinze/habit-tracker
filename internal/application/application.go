package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/database/postgres"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/server"
)

type application struct {
	config   config.Config
	Logger   *slog.Logger
	server   *server.Server
	database *postgres.Database
}

func (app *application) Run() error {
	// Create channel for server error
	errCh := make(chan error)

	// Start server in the background
	go func() {
		app.Logger.Info("starting application server")

		if err := app.server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// Listen for operating system shutdown signal.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// Wait for which ever event happens first
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		app.Logger.Info("received shutdown signal")
	}

	// Gracefully shutdown the server
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		app.config.HttpServer.ShutDownTimeout*time.Second,
	)
	defer cancel()

	if err := app.server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	// Shutdown the database
	if err := app.database.Close(); err != nil {
		return err
	}

	app.Logger.Info("application shutdown complete")

	return nil
}
