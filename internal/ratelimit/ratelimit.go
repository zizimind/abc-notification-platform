// Package ratelimit implements a distributed token-bucket rate limiter backed by
// Redis. Token bucket allows a bounded burst (up to capacity) then enforces a
// steady refill rate, avoiding the boundary-burst flaw of a fixed-window counter.
package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// tokenBucket refills lazily: on each call it credits tokens for the elapsed time
// since the last call (capped at capacity), then tries to consume one. The whole
// read-modify-write runs in a single Lua script so it is atomic under concurrency
// across many API instances. Returns {allowed, retry_after_ms}.
var tokenBucket = redis.NewScript(`
local capacity    = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2]) -- tokens per millisecond
local now         = tonumber(ARGV[3]) -- unix millis
local requested   = tonumber(ARGV[4])

local state  = redis.call("HMGET", KEYS[1], "tokens", "ts")
local tokens = tonumber(state[1])
local ts     = tonumber(state[2])
if tokens == nil then
  tokens = capacity
  ts = now
end

local elapsed = now - ts
if elapsed < 0 then elapsed = 0 end
tokens = math.min(capacity, tokens + elapsed * refill_rate)

local allowed  = 0
local retry_ms = 0
if tokens >= requested then
  tokens  = tokens - requested
  allowed = 1
else
  retry_ms = math.ceil((requested - tokens) / refill_rate)
end

redis.call("HSET", KEYS[1], "tokens", tokens, "ts", now)
-- expire an idle bucket after it would be fully refilled, to reclaim memory.
redis.call("PEXPIRE", KEYS[1], math.ceil(capacity / refill_rate) + 1000)
return {allowed, retry_ms}
`)

type Limiter struct{ rdb *redis.Client }

func NewLimiter(rdb *redis.Client) *Limiter { return &Limiter{rdb: rdb} }

// Allow reports whether a request for `key` may proceed under a bucket of size
// `limit` that fully refills over `window`. When blocked it returns how long to
// wait before a token is available (suitable for a Retry-After header).
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	return l.allowAt(ctx, key, limit, window, time.Now().UnixMilli())
}

// allowAt is Allow with an injectable clock so refill behavior is deterministically testable.
func (l *Limiter) allowAt(ctx context.Context, key string, limit int, window time.Duration, nowMs int64) (bool, time.Duration, error) {
	// Refill the full bucket over the window: rate = capacity / window(ms).
	refillPerMs := float64(limit) / float64(window.Milliseconds())
	res, err := tokenBucket.Run(ctx, l.rdb, []string{key}, limit, refillPerMs, nowMs, 1).Slice()
	if err != nil {
		return false, 0, err
	}
	allowed := res[0].(int64) == 1
	retryMs := res[1].(int64)
	return allowed, time.Duration(retryMs) * time.Millisecond, nil
}
