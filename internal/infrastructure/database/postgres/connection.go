package postgres

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"

	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
)

type Database struct {
	DB *sql.DB
}

func New(cfg config.Config) (*Database, error) {
	// Open DB connection pools
	db, err := sql.Open("postgres", cfg.Database.DSN)
	if err != nil {
		return nil, err
	}

	// Configure DB connection pool
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetConnMaxIdleTime(cfg.Database.MaxIdleTime)
	db.SetConnMaxLifetime(cfg.Database.MaxLifeTime)

	// Ping DB to test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return &Database{
		DB: db,
	}, nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}
