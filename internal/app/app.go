// Package app configures and runs application.
package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go-rate-limiter/config"
	v1 "go-rate-limiter/internal/router/v1/http"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/httpserver"
	"go-rate-limiter/pkg/logger"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// HTTP Server
	httpServer := httpserver.New(httpserver.Port(cfg.HTTP.Port), httpserver.Prefork(cfg.HTTP.UsePreforkMode))

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	} else {
		defer redisClient.Close()
	}

	// Register Redis
	httpServer.RedisClient = redisClient

	v1.NewRouter(httpServer, cfg, l)

	// Start servers
	httpServer.Start()

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}
