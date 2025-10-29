# Go Rate Limiter

A **production-grade rate limiter service** built in Go, supporting multiple rate-limiting algorithms and distributed caching using Redis.

---

## 🚀 Quick Start

### Project Structure & Template

This project is based on the excellent **[go-clean-template](https://github.com/evrone/go-clean-template)** by Evrone.


### Prerequisites
- **Go** 1.23+
- **Redis** (for distributed rate limiting)
- **Docker & Docker Compose** (optional, for local setup)

### External Dependencies

This project uses a few well-known Go packages to ensure reliability, validation, structured logging, and performance:

| Package | Purpose |
|----------|----------|
| **[`github.com/caarlos0/env/v11`](https://github.com/caarlos0/env)** | Simple, zero-dependency environment variable parser. Used for configuration loading (e.g., rate limits, ports, Redis address). |
| **[`github.com/go-playground/validator/v10`](https://github.com/go-playground/validator)** | Provides struct validation. Used to validate configuration and input data (ensures correct limits, window durations, etc.). |
| **[`github.com/gofiber/fiber/v2`](https://github.com/gofiber/fiber)** | Fast, minimalist web framework inspired by Express.js. Used to build the example HTTP server that applies the rate limiter middleware. |
| **[`github.com/rs/zerolog`](https://github.com/rs/zerolog)** | High-performance structured logger. Used for consistent, leveled logs (info, debug, error) throughout the service. |
| **[`github.com/go-redis/redis/v9`](https://github.com/go-redis/redis)** | Official Redis client for Go. Used to implement the distributed rate limiter with atomic operations (`INCR` + `EXPIRE`). |
| **[`github.com/stretchr/testify`](https://github.com/stretchr/testify)** | Testing toolkit for assertions and mocking. Used for clean and readable unit tests. |


### Running the Project
```
# Start dependencies (Redis)
make compose-up

# Run the application
make run
```
**The server will start on http://localhost:8080**

## 🏗️ Architecture Overview
```
HTTP Layer
    ↓
Middleware (Rate Limiter)
    ↓
Controller
    ↓
Usecase (Business Logic)
    ↓
Repository (Redis/Persistence)
```

## 📁 Folder Structure
```
go-rate-limiter/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── app/
│       └── main.go
├── config/
│   └── config.go
├── integration-test/
│   ├── integration_rate_limit_test.go
│   ├── integration_test_api_test.go
│   └── integration_test.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── controller/
│   │   └── v1/
│   │       └── http/
│   │           ├── rate-limit/
│   │           │   ├── error.go
│   │           │   └── rate_limit.go
│   │           └── test-api/
│   │               └── test_api.go
│   ├── helper/
│   │   └── ratelimiter/
│   │       ├── limiter.go
│   │       ├── limiter_test.go
│   │       ├── options.go
│   │       ├── redis_limiter.go
│   │       └── redis_limiter_test.go
│   ├── router/
│   │   └── v1/
│   │       └── http/
│   │           ├── router.go
│   │           └── middleware/
│   │               ├── logger.go
│   │               ├── ratelimit.go
│   │               └── recovery.go
│   └── usecase/
│       └── rate-limit/
│           ├── contracts.go
│           ├── rate_limit_test.go
│           ├── mocks_usecase_test.go
│           └── rate-limit/
│               └── rate_limit.go
└── pkg/
    ├── cache/
    │   └── redis/
    │       ├── options.go
    │       └── redis.go
    ├── httpserver/
    │   ├── options.go
    │   └── server.go
    └── logger/
        └── logger.go

```

## 🧩 Key Design Patterns
- **Clean Architecture** – Clear separation between layers for maintainability.
- **Dependency Injection** – Easily switch rate limiter implementations.
- **Strategy Pattern** – Support for multiple rate-limiting algorithms.
- **Middleware Pattern** – Non-intrusive integration with HTTP handlers.

## 🗂️ Folder Structure Rationale
| Directory           | Purpose                                                |
| ------------------- | ------------------------------------------------------ |
| `cmd/app/`          | Application entry point following 12-factor principles |
| `internal/`         | Core application logic (non-exported)                  |
| `pkg/`              | Reusable, shareable utility packages                   |
| `config/`           | Centralized configuration management                   |
| `integration-test/` | End-to-end and integration testing suite               |

## ⚙️ Rate Limiting Algorithms
### 🧮 Fixed Window Counter

**Implementation**: internal/helper/ratelimiter/redis_limiter.go \
**Mechanism**: Counts requests in fixed intervals (e.g., 100 req/min)

**Pros**:
- Simple and memory efficient
- Low computational overhead

**Cons**:
- Allows bursts at window boundaries

### 🌐 Redis-Based Distributed Rate Limiting
**Implementation**: pkg/cache/redis/redis.go \
**Features**:
- Atomic increments via INCR
- Automatic key expiration
- Consistent across distributed nodes

## Suggested Improvements
- **Token Bucket limiter** (burst handling)
   - Implement a token bucket algorithm per-client.
   - Use atomic operations or Redis Lua script for distributed token refill and consume.

- **Stricter concurrency tests**
   - Add stress tests that spawn many goroutines concurrently calling `Allow` to validate race conditions.
   - Use `-race` in CI.

- **Metrics & Observability**
   - Add Prometheus metrics for `requests_allowed`, `requests_denied`, `limit_configs`.
   - Expose /metrics endpoint.
- **CI & Coverage**
   - Add GitHub Actions workflow that runs `go test ./... -coverprofile` and fails if coverage <80%.