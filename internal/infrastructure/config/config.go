package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HttpServer httpServerConfig
	Database   databaseConfig
}

type httpServerConfig struct {
	Addr              string
	MaxHeaderByte     int
	ReadTimeout       time.Duration
	IdleTimeout       time.Duration
	WriteTimeout      time.Duration
	ReadHeaderTimeout time.Duration
	ShutDownTimeout   time.Duration
}

type databaseConfig struct {
	DSN          string
	MaxIdleConns int
	MaxOpenConns int
	MaxIdleTime  time.Duration
	MaxLifeTime  time.Duration
}

func Load() Config {
	httpServer := httpServerConfig{
		Addr:              getEnvString("HTTP_SERVER_PORT", ":8080"),
		ReadTimeout:       getEnvTime("HTTP_SERVER_READ_TIMEOUT", 15*time.Second),
		IdleTimeout:       getEnvTime("HTTP_SERVER_IDLE_TIMEOUT", 15*time.Second),
		WriteTimeout:      getEnvTime("HTTP_SERVER_WRITE_TIMEOUT", 15*time.Second),
		ReadHeaderTimeout: getEnvTime("HTTP_SERVER_READ_HEADER_TIMEOUT", 15*time.Second),
		ShutDownTimeout:   getEnvTime("HTTP_SERVER_SHUTDOWN_TIMEOUT", 15*time.Second),
		MaxHeaderByte:     getEnvInt("HTTP_SERVER_MAX_HEADER_BYTE", 1>>20),
	}

	db := databaseConfig{
		DSN:          getEnvString("DB_DSN", "postgresql://postgres:postgres@localhost:5432/habit_tracker?sslmode=disable"),
		MaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 10),
		MaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxLifeTime:  getEnvTime("DB_MAX_LIFE_TIME", 1*time.Hour),
		MaxIdleTime:  getEnvTime("DB_MAX_IDLE_TIME", 5*time.Minute),
	}

	return Config{
		HttpServer: httpServer,
		Database:   db,
	}
}

func getEnvString(key string, defaultValue string) string {
	if key != "" {
		value := os.Getenv(key)

		if value != "" {
			return value
		}
	}
	return defaultValue
}

func getEnvTime(key string, defaultValue time.Duration) time.Duration {
	if key != "" {
		value, err := time.ParseDuration(os.Getenv(key))
		if err != nil {
			return value
		}
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if key != "" {
		value, err := strconv.Atoi(os.Getenv(key))
		if err != nil {
			return value
		}
	}

	return defaultValue
}
