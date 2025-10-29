// Package v1 implements routing paths. Each services in own file.
package http

import (
	"net/http"

	"go-rate-limiter/config"
	rateLimit "go-rate-limiter/internal/controller/v1/http/rate-limit"
	tetsAPI "go-rate-limiter/internal/controller/v1/http/test-api"
	"go-rate-limiter/internal/router/v1/http/middleware"
	"go-rate-limiter/pkg/httpserver"
	"go-rate-limiter/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

func NewRouter(server *httpserver.Server, cfg *config.Config, l logger.Interface) {
	// Options
	app := server.App
	app.Use(middleware.Logger(l))
	app.Use(middleware.Recovery(l))

	app.Get("/healthz", func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusOK) })

	// Routers
	apiV1Group := app.Group("/v1")
	{
		rateLimit.NewRateLimitRoutes(apiV1Group, l, server.RedisClient)
		tetsAPI.NewTestAPIRoutes(apiV1Group, l, server.RedisClient)
	}
}
