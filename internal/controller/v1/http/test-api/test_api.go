package testapi

import (
	"net/http"
	"time"

	"go-rate-limiter/internal/router/v1/http/middleware"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/logger"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type testAPIRoutes struct {
	l           logger.Interface
	v           *validator.Validate
	redisClient *redis.RedisClient
}

func NewTestAPIRoutes(apiV1Group fiber.Router, l logger.Interface, redisClient *redis.RedisClient) {
	r := &testAPIRoutes{l, validator.New(validator.WithRequiredStructEnabled()), redisClient}

	testAPIGroup := apiV1Group.Group("/test-api")
	{
		// Apply rate limiting middleware
		testAPIGroup.Use(func(c *fiber.Ctx) error {
			return middleware.RateLimiter(c, redisClient, l, c.IP())
		}).Get("/protected-by-ip", r.protectedEndpointByIP)

		testAPIGroup.Use(func(c *fiber.Ctx) error {
			return middleware.RateLimiter(c, redisClient, l, c.Get("X-API-Key"))
		}).Get("/protected-by-api-key", r.protectedEndpointByAPIKey)

		testAPIGroup.Use(func(c *fiber.Ctx) error {
			authHeader := c.Get("Authorization")
			token := ""
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				token = authHeader[7:]
			}
			return middleware.RateLimiter(c, redisClient, l, token)
		}).Get("/protected-by-token", r.protectedEndpointByToken)
	}
}

type testAPIResponse struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
	Client  string    `json:"client"`
}

func (r *testAPIRoutes) protectedEndpointByIP(ctx *fiber.Ctx) error {
	clientID, _ := ctx.Locals("client_id").(string)
	return ctx.Status(http.StatusOK).JSON(testAPIResponse{
		Message: "This is a protected endpoint by IP",
		Time:    time.Now(),
		Client:  clientID,
	})
}

func (r *testAPIRoutes) protectedEndpointByAPIKey(ctx *fiber.Ctx) error {
	clientID, _ := ctx.Locals("client_id").(string)
	return ctx.Status(http.StatusOK).JSON(testAPIResponse{
		Message: "This is a protected endpoint by API Key",
		Time:    time.Now(),
		Client:  clientID,
	})
}

func (r *testAPIRoutes) protectedEndpointByToken(ctx *fiber.Ctx) error {
	clientID, _ := ctx.Locals("client_id").(string)
	return ctx.Status(http.StatusOK).JSON(testAPIResponse{
		Message: "This is a protected endpoint by Token",
		Time:    time.Now(),
		Client:  clientID,
	})
}
