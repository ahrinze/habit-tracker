package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/ahrinze/habit-tracker/internal/config"
	"github.com/ahrinze/habit-tracker/internal/server"
)

type Application struct {
	Config config.Config
	Logger *slog.Logger
	Server *server.Server
}

func (app *Application) Start() <-chan error {
	errCh := make(chan error, 1)

	go func() {
		app.Logger.Info(
			"starting server",
			"addr", app.Config.HttpServer.Addr,
		)

		if err := app.Server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	return errCh
}

func (app *Application) Shutdown() error {
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	return app.Server.Shutdown(shutdownCtx)
}
