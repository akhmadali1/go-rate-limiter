package redis

import (
	"context"
	"fmt"
	"go-rate-limiter/config"
	"time"

	"github.com/redis/go-redis/v9"
)

type Options struct {
	MaxRetries      int
	MinRetryBackoff time.Duration
	MaxRetryBackoff time.Duration
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
}

var DefaultOptions = Options{
	MaxRetries:      5,
	MinRetryBackoff: 300 * time.Millisecond,
	MaxRetryBackoff: 500 * time.Millisecond,
	DialTimeout:     5 * time.Second,
	ReadTimeout:     5 * time.Second,
	WriteTimeout:    3 * time.Second,
}

// New returns new redis client
func New(cfg config.Redis, opts ...Options) (*RedisClient, error) {
	redisHost := cfg.Address
	if redisHost == "" {
		redisHost = "localhost:6379"
	}

	// Use provided options or defaults
	options := DefaultOptions
	if len(opts) > 0 {
		options = opts[0]
	}

	client := redis.NewClient(&redis.Options{
		Addr:            redisHost,
		MinIdleConns:    cfg.MinIdleCons,
		PoolSize:        cfg.PoolSize,
		PoolTimeout:     time.Duration(cfg.PoolTimeout) * time.Second,
		Password:        cfg.Password,
		DB:              cfg.DB,
		MaxRetries:      options.MaxRetries,
		MinRetryBackoff: options.MinRetryBackoff,
		MaxRetryBackoff: options.MaxRetryBackoff,
		DialTimeout:     options.DialTimeout,
		ReadTimeout:     options.ReadTimeout,
		WriteTimeout:    options.WriteTimeout,
	})

	standaloneClient := &RedisClient{
		client: client,
		ctx:    context.Background(),
	}

	if err := standaloneClient.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis at %s: %w", redisHost, err)
	}

	return standaloneClient, nil
}
