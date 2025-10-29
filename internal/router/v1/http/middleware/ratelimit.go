package middleware

import (
	// ratelimit "go-rate-limiter/internal/usecase/rate-limit/rate-limit"

	"go-rate-limiter/internal/helper/ratelimiter"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/logger"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RateLimiter(c *fiber.Ctx, redisClient *redis.RedisClient, logger logger.Interface, clientID string) error {
	if clientID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Authorization required"})
	}

	var lim ratelimiter.Limiter
	if redisClient != nil {
		logger.Debug("[Init] Using Redis-based limiter")
		lim = ratelimiter.NewRedisFixedWindow(redisClient)
	} else {
		logger.Debug("[Init] Using in-memory limiter")
		lim = ratelimiter.NewInMemoryFixedWindow()
	}

	limit := 0
	window := 0
	if cfg, ok := lim.GetConfig(clientID); ok {
		limit = cfg.Limit
		window = int(cfg.Window.Seconds())
	}

	// Use CheckRateLimit which calls Allow (consumes a request)
	status, err := lim.Allow(c.UserContext(), clientID, limit, time.Duration(window)*time.Second, false)
	if err != nil {
		logger.Error("Rate limit check failed: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
	}

	// Set rate limit headers
	c.Set("X-RateLimit-Limit", strconv.Itoa(status.Limit))
	c.Set("X-RateLimit-Remaining", strconv.Itoa(status.Remaining))
	c.Set("X-RateLimit-Reset", status.ResetTime.Format("2006-01-02T15:04:05Z"))

	if !status.Allowed {
		c.Set("Retry-After", strconv.Itoa(status.RetryAfter))
		return c.Status(429).JSON(fiber.Map{
			"error":       "Rate limit exceeded",
			"retry_after": status.RetryAfter,
			"limit":       status.Limit,
			"remaining":   status.Remaining,
		})
	}

	c.Locals("client_id", clientID)
	return c.Next()
}
