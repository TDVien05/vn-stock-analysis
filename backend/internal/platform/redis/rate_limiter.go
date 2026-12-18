package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RateLimiter satisfies the RateLimiter interface of platform/httpx with a fixed window counter. Key: rl:{key}.
type RateLimiter struct{ rdb *goredis.Client }

// NewRateLimiter returns a Redis rate limiter.
func NewRateLimiter(rdb *goredis.Client) *RateLimiter { return &RateLimiter{rdb: rdb} }

var incrWithExpire = goredis.NewScript(`
local n = redis.call("INCRBY", KEYS[1], ARGV[2])
if n == tonumber(ARGV[2]) then redis.call("PEXPIRE", KEYS[1], ARGV[1]) end
return n`)

// Allow counts one attempt and reports whether it is within the limit.
func (r *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	return r.AllowN(ctx, key, 1, limit, window)
}

// AllowN counts n units at once (for example the URLs of one fetch) and reports whether the total in
// the window is still within the limit. Units over the limit are still counted, so a caller that keeps
// pushing stays refused until the window ends.
func (r *RateLimiter) AllowN(ctx context.Context, key string, n, limit int, window time.Duration) (bool, error) {
	total, err := incrWithExpire.Run(ctx, r.rdb, []string{"rl:" + key}, window.Milliseconds(), n).Int()
	if err != nil {
		return false, err
	}
	return total <= limit, nil
}
