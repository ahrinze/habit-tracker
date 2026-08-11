package app

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
	postgres "github.com/ahrinze/habit-tracker/internal/infrastructure/database"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/logger"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/server"
	"github.com/joho/godotenv"
)

func New() (*application, error) {
	// Load environment variables into the app (dev only)
	if err := godotenv.Load(); err != nil {
		log.Println("couldn't load .env files")
	}

	// Load all application infra
	log := logger.New()

	cfg := config.Load()

	db, err := postgres.New(cfg)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	// TODO; Move all routers into the router package
	mux.HandleFunc("/health", healthHandler)

	srv := server.New(cfg, mux)

	return &application{
		Config:   cfg,
		Logger:   log,
		Server:   srv,
		Database: db,
	}, nil
}

// TODO: Remove this into the handler package
func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("received request: [%s]\n", r.URL.Path)
	io.WriteString(w, "Works\n")
}
