package ratelimiter

import (
	"context"
	"go-rate-limiter/config"
	"go-rate-limiter/pkg/cache/redis"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setupRedis(t *testing.T, redisClient *redis.RedisClient) *RedisFixedWindow {
	t.Helper()

	return &RedisFixedWindow{client: redisClient}
}

func TestRedisFixedWindowBasic(t *testing.T) {
	cfg, err := config.NewConfig()
	if err != nil {
		t.Logf("config error: %v", err.Error())
	}

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		t.Skip("Redis not available, skipping integration test:", err)
	} else {
		defer redisClient.Close()
		if err := redisClient.Ping(); err != nil {
			t.Skip("Redis can't be reached, skipping integration test:", err)
		}
	}

	lim := setupRedis(t, redisClient)
	client := "redis-client-1"

	ctx := context.Background()
	limit := 3
	window := 3 * time.Second

	// Allow first 3 requests
	for i := 1; i <= 3; i++ {
		res, err := lim.Allow(ctx, client, limit, window, false)
		require.NoError(t, err)
		require.Equal(t, limit, res.Limit)
		require.Equal(t, limit-i, res.Remaining)
	}

	// 4th should be blocked
	res, err := lim.Allow(ctx, client, limit, window, false)
	require.NoError(t, err)
	require.Equal(t, 0, res.Remaining)
	require.GreaterOrEqual(t, int(time.Until(res.ResetTime).Seconds()), 0)
}

func TestRedisFixedWindowResetsAfterWindow(t *testing.T) {
	cfg, err := config.NewConfig()
	if err != nil {
		t.Logf("config error: %v", err.Error())
	}

	// Redis
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		t.Skip("Redis not available, skipping integration test:", err)
	} else {
		defer redisClient.Close()
		if err := redisClient.Ping(); err != nil {
			t.Skip("Redis can't be reached, skipping integration test:", err)
		}
	}

	lim := setupRedis(t, redisClient)
	client := "redis-client-2"
	ctx := context.Background()
	limit := 2
	window := 2 * time.Second

	// Exhaust limit
	for i := 0; i < limit; i++ {
		_, _ = lim.Allow(ctx, client, limit, window, false)
	}
	res, _ := lim.Allow(ctx, client, limit, window, false)
	require.Equal(t, 0, res.Remaining)

	// Wait for reset
	time.Sleep(window + 500*time.Millisecond)
	res2, err := lim.Allow(ctx, client, limit, window, false)
	require.NoError(t, err)
	require.Equal(t, limit-1, res2.Remaining)
}
