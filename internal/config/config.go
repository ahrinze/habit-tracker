package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HttpServer httpServerConfig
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

func Load() Config {
	httpServer := httpServerConfig{
		Addr:              getEnvString("PORT", ":8080"),
		ReadTimeout:       getEnvTime("HTTP_SERVER_READ_TIMEOUT", 15*time.Second),
		IdleTimeout:       getEnvTime("HTTP_SERVER_IDLE_TIMEOUT", 15*time.Second),
		WriteTimeout:      getEnvTime("HTTP_SERVER_WRITE_TIMEOUT", 15*time.Second),
		ReadHeaderTimeout: getEnvTime("HTTP_SERVER_READ_HEADER_TIMEOUT", 15*time.Second),
		ShutDownTimeout:   getEnvTime("HTTP_SERVER_SHUTDOWN_TIMEOUT", 15*time.Second),
		MaxHeaderByte:     getEnvtInt("HTTP_SERVER_MAX_HEADER_BYTE", 1>>20),
	}

	return Config{
		HttpServer: httpServer,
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

func getEnvtInt(key string, defaultValue int) int {
	if key != "" {
		value, err := strconv.Atoi(os.Getenv(key))
		if err != nil {
			return value
		}
	}

	return defaultValue
}
