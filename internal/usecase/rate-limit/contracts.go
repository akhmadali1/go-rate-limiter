package usecase

import (
	"context"
	"go-rate-limiter/internal/helper/ratelimiter"
)

//go:generate mockgen -source=contracts.go -destination=./mocks_usecase_test.go -package=usecase_test
type RateLimitUseCase interface {
	GetAllRateLimitConfigs(ctx context.Context) (map[string]ratelimiter.RateLimitResult, error)
	CreateRateLimitConfig(ctx context.Context, config ratelimiter.RateLimitResult) (*ratelimiter.RateLimitResult, error)
	UpdateCreateLimitConfig(ctx context.Context, config ratelimiter.RateLimitConfig) (*ratelimiter.RateLimitResult, error)
	DeleteRateLimitConfig(ctx context.Context, clientId string) error
}
