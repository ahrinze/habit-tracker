package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ahrinze/habit-tracker/internal/config"
	"github.com/ahrinze/habit-tracker/internal/server"
)

type application struct {
	Config config.Config
	Logger *slog.Logger
	Server *server.Server
}

func (app *application) Run() error {
	errCh := make(chan error)

	go func() {
		app.Logger.Info("starting application server")

		if err := app.Server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		app.Logger.Info("received shutdown signal")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		app.Config.HttpServer.ShutDownTimeout*time.Second,
	)
	defer cancel()

	if err := app.Server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	app.Logger.Info("application shutdown complete")

	return nil
}
