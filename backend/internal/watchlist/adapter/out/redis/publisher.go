// Package redis hands the watched symbols to the market worker.
package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/watchlist/domain"
	"stock-analysis/backend/internal/watchlist/port/out"
)

// watchedKey is the contract with the market worker (market/adapter/out/redis.WatchedKey): a sorted
// set, symbol -> number of users watching it. It is replaced whole on every publish.
const watchedKey = "mkt:watched"

// watchedTTL outlives the 5-minute reconcile, but not an API that has been gone for long.
const watchedTTL = time.Hour

// Publisher implements out.WatchedPublisher.
type Publisher struct{ rdb *goredis.Client }

var _ out.WatchedPublisher = (*Publisher)(nil)

// NewPublisher returns the Redis publisher.
func NewPublisher(rdb *goredis.Client) *Publisher { return &Publisher{rdb: rdb} }

// Publish replaces the set atomically.
func (p *Publisher) Publish(ctx context.Context, counts []domain.WatchedCount) error {
	pipe := p.rdb.TxPipeline()
	pipe.Del(ctx, watchedKey)
	if len(counts) > 0 {
		zs := make([]goredis.Z, len(counts))
		for i, c := range counts {
			zs[i] = goredis.Z{Score: float64(c.Watchers), Member: c.Symbol}
		}
		pipe.ZAdd(ctx, watchedKey, zs...)
		pipe.Expire(ctx, watchedKey, watchedTTL)
	}
	_, err := pipe.Exec(ctx)
	return err
}
