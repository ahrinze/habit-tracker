package app

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/database/postgres"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/hasher"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/logger"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/server"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/tokenizer"
	"github.com/ahrinze/habit-tracker/internal/transport/http/handler"
	"github.com/ahrinze/habit-tracker/internal/transport/http/router"
	"github.com/joho/godotenv"
)

func New() (*application, error) {
	// Load environment variables into the app (dev only)
	if err := godotenv.Load(); err != nil {
		log.Println("couldn't load .env files")
	}

	log := logger.New()

	cfg := config.Load()

	db, err := postgres.New(cfg)
	if err != nil {
		return nil, err
	}

	// Repositories
	userRepo := postgres.NewUserRepository(db.DB)
	authRepo := postgres.NewAuthRepository(db.DB)
	sessionRepo := postgres.NewSessionRepoitory(db.DB)

	tokenizer := tokenizer.NewTokenizer(cfg)

	hasher := hasher.NewHasher()

	authService := auth.NewAuthService(userRepo, authRepo, sessionRepo, tokenizer, hasher)

	authHandler := handler.NewAuthHandler(authService)

	mux := router.NewRouter()
	mux.HandleFunc("POST /login", authHandler.Login)
	// TODO; Move all routers into the router package
	mux.HandleFunc("/health", healthHandler)

	srv := server.New(cfg, mux)

	return &application{
		config:   cfg,
		Logger:   log,
		server:   srv,
		database: db,
	}, nil
}

// TODO: Remove this into the handler package
func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("received request: [%s]\n", r.URL.Path)
	io.WriteString(w, "Works\n")
}
