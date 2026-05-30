package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

type redisRateLimiter struct {
	rdb    *redis.Client
	prefix string
}

func NewRedisRateLimiter(rdb *redis.Client) RateLimiter {
	return &redisRateLimiter{
		rdb:    rdb,
		prefix: "rl",
	}
}

const rateLimitLuaScript = `
local current = redis.call("INCR", KEYS[1])

if current == 1 then
	redis.call("PEXPIRE", KEYS[1], ARGV[1])
end

return current
`

func (l *redisRateLimiter) Allow(
	ctx context.Context,
	key string,
	limit int,
	window time.Duration,
) (bool, error) {
	key = strings.TrimSpace(key)

	if key == "" {
		return false, fmt.Errorf("rate limiter key is required")
	}

	if limit <= 0 {
		return false, fmt.Errorf("rate limiter limit must be greater than 0")
	}

	if window <= 0 {
		return false, fmt.Errorf("rate limiter window must be greater than 0")
	}

	fullKey := fmt.Sprintf("%s:%s", l.prefix, key)

	count, err := l.rdb.Eval(
		ctx,
		rateLimitLuaScript,
		[]string{fullKey},
		int(window.Milliseconds()),
	).Int64()

	if err != nil {
		return false, err
	}

	return count <= int64(limit), nil
}

// For loacl development
// rateLimiter := auth.NewNoopRateLimiter() instead of
// rateLimiter := auth.NewRedisRateLimiter(redisClient)

type noopRateLimiter struct{}

func NewNoopRateLimiter() RateLimiter {
	return &noopRateLimiter{}
}

func (l *noopRateLimiter) Allow(
	ctx context.Context,
	key string,
	limit int,
	window time.Duration,
) (bool, error) {
	return true, nil
}