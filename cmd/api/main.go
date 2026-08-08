package main

import (
	"context"
	"os/signal"
	"syscall"

	app "github.com/ahrinze/habit-tracker/internal/application"
)

func main() {
	app := app.New()

	srvErr := app.Start()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case <-srvErr:
		app.Logger.Error(
			"server couldn't start",
			"err", srvErr,
		)
	case <-ctx.Done():
		app.Logger.Info("received shutdown signal")

		if err := app.Shutdown(); err != nil {
			app.Logger.Error(
				"application shutdown failed",
				"err", err,
			)
		}
	}

	app.Logger.Info("application shutdown completed")
}
