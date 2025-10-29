package ratelimiter

import (
	"context"
	"sync"
	"time"
)

// InMemoryFixedWindow implements Limiter with a mutex-protected map
type InMemoryFixedWindow struct {
	mu      sync.Mutex
	windows map[string]*windowEntry
	configs map[string]RateLimitConfig
}

type windowEntry struct {
	Count     int
	ExpiresAt time.Time
}

func NewInMemoryFixedWindow() *InMemoryFixedWindow {
	return &InMemoryFixedWindow{
		windows: make(map[string]*windowEntry),
		configs: make(map[string]RateLimitConfig),
	}
}

// SetConfig sets per-client configuration
func (i *InMemoryFixedWindow) SetConfig(clientID string, limit int, window time.Duration) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.configs[clientID] = RateLimitConfig{ClientID: clientID, Limit: limit, Window: window}
}

// GetConfig returns config and whether it exists
func (i *InMemoryFixedWindow) GetConfig(clientID string) (RateLimitConfig, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	c, ok := i.configs[clientID]
	return c, ok
}

// DeleteConfig removes a config
func (i *InMemoryFixedWindow) DeleteConfig(clientID string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.configs, clientID)
	delete(i.windows, clientID)
}

// Allow checks and consumes a request
func (i *InMemoryFixedWindow) Allow(ctx context.Context, clientID string, limit int, window time.Duration, isAdmin bool) (*RateLimitResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	now := time.Now()
	i.mu.Lock()
	defer i.mu.Unlock()

	we, ok := i.windows[clientID]
	if !ok || now.After(we.ExpiresAt) {
		we = &windowEntry{Count: 0, ExpiresAt: now.Add(window)}
		i.windows[clientID] = we
	}

	current := we.Count
	allowed := current < limit

	if !isAdmin {
		// Only increment for regular users
		we.Count++
		current = we.Count
		allowed = current <= limit
	}

	remaining := limit - current
	if !allowed {
		remaining = 0
	}

	reset := we.ExpiresAt

	return &RateLimitResult{
		Limit:      limit,
		Remaining:  remaining,
		ResetTime:  reset,
		Current:    current,
		Allowed:    allowed,
		RetryAfter: int(time.Until(reset).Seconds()),
	}, nil
}

func (i *InMemoryFixedWindow) Configs() map[string]RateLimitConfig {
	return i.configs
}
