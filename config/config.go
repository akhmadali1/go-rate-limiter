package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	// Config -.
	Config struct {
		App   App
		HTTP  HTTP
		Log   Log
		Redis Redis
	}

	// App -.
	App struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	// HTTP -.
	HTTP struct {
		Port           string `env:"HTTP_PORT,required"`
		UsePreforkMode bool   `env:"HTTP_USE_PREFORK_MODE" envDefault:"false"`
	}

	// Log -.
	Log struct {
		Level string `env:"LOG_LEVEL,required"`
	}

	// Redis -.
	Redis struct {
		Address     string `env:"REDIS_ADDRESS,required"`
		Password    string `env:"REDIS_PASSWORD"`
		DefaultDb   string `env:"REDIS_DEFAULT_DB,required"`
		MinIdleCons int    `env:"REDIS_MIN_IDLE_CONS,required" envDefault:"200"`
		PoolSize    int    `env:"REDIS_POOL_SIZE,required" envDefault:"12000"`
		PoolTimeout int    `env:"REDIS_POOL_TIMEOUT,required" envDefault:"240"`
		DB          int    `env:"REDIS_DB,required" envDefault:"0"`
	}
)

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
