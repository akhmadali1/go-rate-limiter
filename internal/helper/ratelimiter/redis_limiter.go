package ratelimiter

import (
	"context"
	"fmt"
	"go-rate-limiter/pkg/cache/redis"
	"strconv"
	"sync"
	"time"
)

var (
	// RedisKeyPrefix allows test isolation.
	// In tests, set this to "test:" to avoid polluting real data.
	RedisKeyPrefix = ""
)

type RedisFixedWindow struct {
	client *redis.RedisClient
	mu     sync.Mutex
}

func NewRedisFixedWindow(redisClient *redis.RedisClient) *RedisFixedWindow {
	return &RedisFixedWindow{client: redisClient}
}

func (r *RedisFixedWindow) Allow(ctx context.Context, clientID string, limit int, window time.Duration, isAdmin bool) (*RateLimitResult, error) {
	now := time.Now()
	key := fmt.Sprintf("%srate:%s", RedisKeyPrefix, clientID)
	reset := now.Truncate(window).Add(window)

	lua := `
		local current = redis.call("GET", KEYS[1])
		if not current then
			redis.call("SET", KEYS[1], 1, "PX", ARGV[2])
			return {1, ARGV[1] - 1, 1}
		else
			current = tonumber(current)
			if current < tonumber(ARGV[1]) then
				redis.call("INCR", KEYS[1])
				return {1, ARGV[1] - current - 1, current}
			else
				return {0, 0, current}
			end
		end
	`
	ttl := int(window.Milliseconds())

	// If admin, don't increment the counter but still check limits
	if isAdmin {
		res, err := r.client.Eval(`
        local current = redis.call("GET", KEYS[1])
        if not current then
            return {1, ARGV[1] - 1, 0}
        else
            current = tonumber(current)
            if current < tonumber(ARGV[1]) then
                return {1, ARGV[1] - current, current}
            else
                return {0, 0, current}
            end
        end
    `, []string{key}, limit, ttl)

		if err != nil {
			return &RateLimitResult{}, err
		}

		arr, ok := res.([]any)
		if !ok || len(arr) < 2 {
			return &RateLimitResult{}, fmt.Errorf("unexpected redis lua result: %v", res)
		}

		// Convert both safely (string or int)
		var allowed bool
		switch v := arr[0].(type) {
		case int64:
			allowed = v == 1
		case string:
			i, _ := strconv.ParseInt(v, 10, 64)
			allowed = i == 1
		}

		var remaining int
		switch v := arr[1].(type) {
		case int64:
			remaining = int(v)
		case string:
			i, _ := strconv.Atoi(v)
			remaining = i
		}

		// Parse current
		var current int
		switch v := arr[2].(type) {
		case int64:
			current = int(v)
		case string:
			i, _ := strconv.Atoi(v)
			current = i
		}

		return &RateLimitResult{
			Allowed:    allowed,
			Limit:      limit,
			Remaining:  remaining,
			ResetTime:  reset,
			Current:    current,
			RetryAfter: int(time.Until(reset).Seconds()),
			ClientID:   clientID,
		}, nil
	}

	// Regular user logic (original code)
	res, err := r.client.Eval(lua, []string{key}, limit, ttl)
	if err != nil {
		return &RateLimitResult{}, err
	}

	arr, ok := res.([]any)
	if !ok || len(arr) < 2 {
		return &RateLimitResult{}, fmt.Errorf("unexpected redis lua result: %v", res)
	}

	// Convert both safely (string or int)
	var allowed bool
	switch v := arr[0].(type) {
	case int64:
		allowed = v == 1
	case string:
		i, _ := strconv.ParseInt(v, 10, 64)
		allowed = i == 1
	}

	var remaining int
	switch v := arr[1].(type) {
	case int64:
		remaining = int(v)
	case string:
		i, _ := strconv.Atoi(v)
		remaining = i
	}

	// Parse current
	var current int
	switch v := arr[2].(type) {
	case int64:
		current = int(v)
	case string:
		i, _ := strconv.Atoi(v)
		current = i
	}

	return &RateLimitResult{
		Allowed:    allowed,
		Limit:      limit,
		Remaining:  remaining,
		ResetTime:  reset,
		Current:    current,
		RetryAfter: int(time.Until(reset).Seconds()),
		ClientID:   clientID,
	}, nil
}

func (r *RedisFixedWindow) SetConfig(clientID string, limit int, window time.Duration) {
	key := fmt.Sprintf("%sconfig:%s", RedisKeyPrefix, clientID)
	data := fmt.Sprintf("%d:%d", limit, int(window.Seconds()))
	_ = r.client.Set(key, data, 0)
}

func (r *RedisFixedWindow) GetConfig(clientID string) (RateLimitConfig, bool) {
	key := fmt.Sprintf("%sconfig:%s", RedisKeyPrefix, clientID)
	val, err := r.client.Get(key)
	if err != nil {
		return RateLimitConfig{}, false
	}

	var limit, windowSec int
	_, _ = fmt.Sscanf(val, "%d:%d", &limit, &windowSec)
	return RateLimitConfig{Limit: limit, Window: time.Duration(windowSec) * time.Second}, true
}

func (r *RedisFixedWindow) DeleteConfig(clientID string) {
	key := fmt.Sprintf("%sconfig:%s", RedisKeyPrefix, clientID)
	_ = r.client.Delete(key)
}

func (r *RedisFixedWindow) Configs() map[string]RateLimitConfig {
	m := make(map[string]RateLimitConfig)

	keys, err := r.client.Keys(fmt.Sprintf("%sconfig:*", RedisKeyPrefix))
	if err != nil {
		return m
	}
	for _, k := range keys {
		val, err := r.client.Get(k)
		if err != nil {
			continue
		}
		var limit, windowSec int
		_, _ = fmt.Sscanf(val, "%d:%d", &limit, &windowSec)
		id := k[len(fmt.Sprintf("%sconfig:", RedisKeyPrefix)):]
		m[id] = RateLimitConfig{Limit: limit, Window: time.Duration(windowSec) * time.Second}
	}
	return m
}
