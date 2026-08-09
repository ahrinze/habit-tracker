package main

import (
	"log"

	app "github.com/ahrinze/habit-tracker/internal/application"
)

func main() {
	app, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(); err != nil {
		app.Logger.Error(
			"application stopped",
			"err", err,
		)
	}
}
