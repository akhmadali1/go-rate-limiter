package ratelimit

import (
	"context"
	"time"

	"go-rate-limiter/internal/helper/ratelimiter"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/logger"
)

type UseCase struct {
	redisClient *redis.RedisClient
	rateLimiter ratelimiter.Limiter
	logger      logger.Interface
}

func New(redisClient *redis.RedisClient, logger logger.Interface) *UseCase {
	var lim ratelimiter.Limiter
	if redisClient != nil {
		logger.Debug("[Init] Using Redis-based limiter")
		lim = ratelimiter.NewRedisFixedWindow(redisClient)
	} else {
		logger.Debug("[Init] Using in-memory limiter")
		lim = ratelimiter.NewInMemoryFixedWindow()
	}

	return &UseCase{
		redisClient: redisClient,
		rateLimiter: lim,
		logger:      logger,
	}
}

func (uc *UseCase) GetAllRateLimitConfigs(ctx context.Context) (map[string]ratelimiter.RateLimitResult, error) {
	configs := uc.rateLimiter.Configs()
	dataResult := make(map[string]ratelimiter.RateLimitResult)
	for k := range configs {
		result, err := uc.rateLimiter.Allow(ctx, k, configs[k].Limit, configs[k].Window, true)
		if err != nil {
			return nil, err
		}
		dataResult[k] = *result
	}
	return dataResult, nil
}

func (uc *UseCase) CreateRateLimitConfig(ctx context.Context, config ratelimiter.RateLimitConfig) (*ratelimiter.RateLimitResult, error) {
	uc.rateLimiter.SetConfig(config.ClientID, config.Limit, time.Duration(config.Window)*time.Second)
	return uc.rateLimiter.Allow(ctx, config.ClientID, config.Limit, time.Duration(config.Window)*time.Second, true)
}
func (uc *UseCase) UpdateCreateLimitConfig(ctx context.Context, config ratelimiter.RateLimitConfig) (*ratelimiter.RateLimitResult, error) {
	uc.rateLimiter.SetConfig(config.ClientID, config.Limit, time.Duration(config.Window)*time.Second)
	return uc.rateLimiter.Allow(ctx, config.ClientID, config.Limit, time.Duration(config.Window)*time.Second, true)
}
func (uc *UseCase) DeleteRateLimitConfig(ctx context.Context, clientId string) error {
	uc.rateLimiter.DeleteConfig(clientId)
	return nil
}
