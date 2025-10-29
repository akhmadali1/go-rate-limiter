package redis

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

// Get gets the value for the given key.
func (c *RedisClient) Get(key string) (string, error) {
	result, err := c.client.Get(c.ctx, key).Result()
	if redis.Nil == err {
		return result, fiber.ErrNotFound
	}
	return result, err
}

// Set stores the given value for the given key along with a
func (c *RedisClient) Set(key string, val string, ttl time.Duration) error {
	result := c.client.Set(c.ctx, key, val, ttl)
	return result.Err()
}

// Delete deletes the value for the given key.
func (c *RedisClient) Delete(key string) error {
	result := c.client.Del(c.ctx, key)
	return result.Err()
}

// Close closes the storage and will stop any running garbage
func (c *RedisClient) Close() error {
	return c.client.Close()
}

// Ping check connection
func (c *RedisClient) Ping() error {
	_, err := c.client.Ping(c.ctx).Result()
	return err
}

// Eval executes Lua script
func (c *RedisClient) Eval(script string, keys []string, args ...any) (any, error) {
	return c.client.Eval(c.ctx, script, keys, args).Result()
}

// Keys returns all keys matching the pattern
func (c *RedisClient) Keys(pattern string) ([]string, error) {
	return c.client.Keys(c.ctx, pattern).Result()
}
