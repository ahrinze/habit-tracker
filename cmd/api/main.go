package main

import (
	app "github.com/ahrinze/habit-tracker/internal/application"
)

func main() {
	app := app.New()

	if err := app.Run(); err != nil {
		app.Logger.Error(
			"application stopped",
			"err", err,
		)
	}
}
