package ratelimiter

import (
	"context"
	"time"
)

// RateLimitResult returned by Allow
type RateLimitResult struct {
	ClientID   string    `json:"client_id"`
	Allowed    bool      `json:"allowed"`
	Limit      int       `json:"limit"`
	Remaining  int       `json:"remaining"`
	ResetTime  time.Time `json:"reset_time"`
	Current    int       `json:"current"`
	RetryAfter int       `json:"retry_after"`
}

// Limiter interface
type Limiter interface {
	Allow(ctx context.Context, clientID string, limit int, window time.Duration, isAdmin bool) (*RateLimitResult, error)
	SetConfig(clientID string, limit int, window time.Duration)
	GetConfig(clientID string) (RateLimitConfig, bool)
	DeleteConfig(clientID string)
	Configs() map[string]RateLimitConfig
}

// RateLimitConfig holds per-client config
type RateLimitConfig struct {
	ClientID string        `json:"client_id"`
	Limit    int           `json:"limit"`
	Window   time.Duration `json:"window"`
}
