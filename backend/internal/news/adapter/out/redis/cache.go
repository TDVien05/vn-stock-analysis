// Package redis caches news digests and summaries.
package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/news/port/out"
)

// Cache implements out.Cache with plain keys and a TTL: a key already changes when its inputs change,
// so nothing has to be invalidated.
type Cache struct{ rdb *goredis.Client }

var _ out.Cache = (*Cache)(nil)

// NewCache returns the Redis-backed cache.
func NewCache(rdb *goredis.Client) *Cache { return &Cache{rdb: rdb} }

func (c *Cache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	b, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return b, true, nil
}

func (c *Cache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}
