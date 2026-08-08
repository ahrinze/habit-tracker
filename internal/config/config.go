package config

import (
	"os"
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
		Addr: getEnvString("PORT", ":8080"),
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
