package ratelimit

import (
	"net/http"

	"go-rate-limiter/internal/helper/ratelimiter"
	usecase "go-rate-limiter/internal/usecase/rate-limit/rate-limit"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/logger"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type rateLimitRoutes struct {
	uc *usecase.UseCase
	l  logger.Interface
	v  *validator.Validate
}

func NewRateLimitRoutes(apiV1Group fiber.Router, l logger.Interface, redisClient *redis.RedisClient) {
	// Use case
	rateLimitUseCase := usecase.New(redisClient, l)
	r := &rateLimitRoutes{rateLimitUseCase, l, validator.New(validator.WithRequiredStructEnabled())}

	rateLimitGroup := apiV1Group.Group("/rate-limit")
	{
		rateLimitGroup.Get("", r.getAllRateLimitConfig)
		rateLimitGroup.Post("", r.createRateLimitConfig)
		rateLimitGroup.Put("", r.updateCreateLimitConfig)
		rateLimitGroup.Delete("", r.deleteRateLimitConfig)
	}
}

type getRateLimitConfigResponse struct {
	Message          string                                 `json:"message"`
	RateLimitConfigs map[string]ratelimiter.RateLimitResult `json:"rate_limit_configs"`
}

func (r *rateLimitRoutes) getAllRateLimitConfig(ctx *fiber.Ctx) error {
	config, err := r.uc.GetAllRateLimitConfigs(ctx.UserContext())
	if err != nil {
		r.l.Error(err, "http - v1 - getRateLimitConfig")
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	if config == nil {
		return errorResponse(ctx, http.StatusNotFound, "client not found")
	}

	return ctx.Status(http.StatusOK).JSON(getRateLimitConfigResponse{
		Message:          "Success",
		RateLimitConfigs: config,
	})
}

type upsertRateLimitConfigResponse struct {
	Message         string                       `json:"message"`
	RateLimitConfig *ratelimiter.RateLimitResult `json:"rate_limit_config"`
}

func (r *rateLimitRoutes) createRateLimitConfig(ctx *fiber.Ctx) error {
	var configReq ratelimiter.RateLimitConfig
	if err := ctx.BodyParser(&configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, "invalid request body")
	}

	if configReq.ClientID == "" {
		return errorResponse(ctx, http.StatusBadRequest, "clientId is required")
	}

	if err := r.v.Struct(configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	config, err := r.uc.CreateRateLimitConfig(ctx.UserContext(), configReq)
	if err != nil {
		r.l.Error(err, "http - v1 - createRateLimitConfig")
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(upsertRateLimitConfigResponse{
		Message:         "Rate limit configuration created",
		RateLimitConfig: config,
	})
}

func (r *rateLimitRoutes) updateCreateLimitConfig(ctx *fiber.Ctx) error {
	var configReq ratelimiter.RateLimitConfig
	if err := ctx.BodyParser(&configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, "invalid request body")
	}

	if configReq.ClientID == "" {
		return errorResponse(ctx, http.StatusBadRequest, "clientId is required")
	}

	if err := r.v.Struct(configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	config, err := r.uc.UpdateCreateLimitConfig(ctx.UserContext(), configReq)
	if err != nil {
		r.l.Error(err, "http - v1 - updateCreateLimitConfig")
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(upsertRateLimitConfigResponse{
		Message:         "Rate limit configuration updated",
		RateLimitConfig: config,
	})
}

func (r *rateLimitRoutes) deleteRateLimitConfig(ctx *fiber.Ctx) error {
	var configReq ratelimiter.RateLimitResult
	if err := ctx.BodyParser(&configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, "invalid request body")
	}

	if configReq.ClientID == "" {
		return errorResponse(ctx, http.StatusBadRequest, "clientId is required")
	}

	if err := r.v.Struct(configReq); err != nil {
		return errorResponse(ctx, http.StatusBadRequest, err.Error())
	}

	if err := r.uc.DeleteRateLimitConfig(ctx.UserContext(), configReq.ClientID); err != nil {
		r.l.Error(err, "http - v1 - deleteRateLimitConfig")
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(upsertRateLimitConfigResponse{
		Message: "Rate limit configuration deleted",
	})
}
