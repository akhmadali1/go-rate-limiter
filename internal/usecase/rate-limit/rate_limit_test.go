package usecase_test

import (
	"context"
	"fmt"
	"go-rate-limiter/config"
	"go-rate-limiter/internal/helper/ratelimiter"
	ratelimit "go-rate-limiter/internal/usecase/rate-limit/rate-limit"
	"go-rate-limiter/pkg/cache/redis"
	"go-rate-limiter/pkg/logger"
	"log"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

type test struct {
	name string
	mock func()
	res  any
	err  error
}

func rateLimitUseCase(t *testing.T, redisClient *redis.RedisClient, logger logger.Interface) *ratelimit.UseCase {
	t.Helper()

	mockCtl := gomock.NewController(t)
	defer mockCtl.Finish()

	return ratelimit.New(redisClient, logger)
}

func TestGetAllRateLimitConfigs(t *testing.T) { //nolint:tparallel // data races here
	t.Parallel()
	// env
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	// logger
	l := logger.New(cfg.Log.Level)

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	} else {
		defer redisClient.Close()
	}

	rateLimitUseCase := rateLimitUseCase(t, redisClient, l)

	tests := []test{
		{
			name: "empty result",
			res:  nil,
			err:  nil,
		},
	}

	for _, tc := range tests { //nolint:paralleltest // data races here
		localTc := tc

		t.Run(localTc.name, func(t *testing.T) {
			res, err := rateLimitUseCase.GetAllRateLimitConfigs(context.Background())

			require.NotEqual(t, res, localTc.res)
			require.ErrorIs(t, err, localTc.err)
		})
	}
}

func TestCreateRateLimitConfig(t *testing.T) { //nolint:tparallel // data races here
	t.Parallel()
	// env
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	// logger
	l := logger.New(cfg.Log.Level)

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	} else {
		defer redisClient.Close()
	}

	rateLimitUseCase := rateLimitUseCase(t, redisClient, l)

	tests := []test{
		{
			name: "add result",
			res:  "testing-add-rate-limit",
			err:  nil,
		},
	}

	for _, tc := range tests { //nolint:paralleltest // data races here
		localTc := tc

		t.Run(localTc.name, func(t *testing.T) {
			res, err := rateLimitUseCase.CreateRateLimitConfig(context.Background(), ratelimiter.RateLimitConfig{ClientID: "testing-add-rate-limit"})
			require.Equal(t, res.ClientID, localTc.res)
			require.ErrorIs(t, err, localTc.err)
		})
	}
}

func TestUpdateRateLimitConfig(t *testing.T) { //nolint:tparallel // data races here
	t.Parallel()
	// env
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	// logger
	l := logger.New(cfg.Log.Level)

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	} else {
		defer redisClient.Close()
	}

	rateLimitUseCase := rateLimitUseCase(t, redisClient, l)

	tests := []test{
		{
			name: "update limit result",
			res:  20,
			err:  nil,
		},
	}

	for _, tc := range tests { //nolint:paralleltest // data races here
		localTc := tc

		t.Run(localTc.name, func(t *testing.T) {
			res, err := rateLimitUseCase.UpdateCreateLimitConfig(context.Background(), ratelimiter.RateLimitConfig{ClientID: "testing-update-rate-limit", Limit: 20})

			require.Equal(t, res.Limit, localTc.res)
			require.ErrorIs(t, err, localTc.err)
		})
	}
}

func TestDeleteRateLimitConfig(t *testing.T) { //nolint:tparallel // data races here
	t.Parallel()
	// env
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	// logger
	l := logger.New(cfg.Log.Level)

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	} else {
		defer redisClient.Close()
	}

	rateLimitUseCase := rateLimitUseCase(t, redisClient, l)

	tests := []test{
		{
			name: "empty result",
			err:  nil,
		},
	}

	for _, tc := range tests { //nolint:paralleltest // data races here
		localTc := tc

		t.Run(localTc.name, func(t *testing.T) {
			err := rateLimitUseCase.DeleteRateLimitConfig(context.Background(), "")

			require.ErrorIs(t, err, localTc.err)
		})
	}
}
