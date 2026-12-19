// Package redis hands the alerted symbols to the market worker.
package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/alert/domain"
	"stock-analysis/backend/internal/alert/port/out"
)

// alertedKey is the contract with the market worker (market/adapter/out/redis.AlertedKey): a sorted set,
// symbol -> number of users with an active price or volume alert on it. It is replaced whole on every
// publish; the worker adds it to the watched set.
const alertedKey = "mkt:alerted"

// alertedTTL outlives the 5-minute reconcile, but not an API that has been gone for long.
const alertedTTL = time.Hour

// Publisher implements out.AlertedPublisher.
type Publisher struct{ rdb *goredis.Client }

var _ out.AlertedPublisher = (*Publisher)(nil)

// NewPublisher returns the Redis publisher.
func NewPublisher(rdb *goredis.Client) *Publisher { return &Publisher{rdb: rdb} }

// Publish replaces the set atomically.
func (p *Publisher) Publish(ctx context.Context, counts []domain.SymbolCount) error {
	pipe := p.rdb.TxPipeline()
	pipe.Del(ctx, alertedKey)
	if len(counts) > 0 {
		zs := make([]goredis.Z, len(counts))
		for i, c := range counts {
			zs[i] = goredis.Z{Score: float64(c.Users), Member: c.Symbol}
		}
		pipe.ZAdd(ctx, alertedKey, zs...)
		pipe.Expire(ctx, alertedKey, alertedTTL)
	}
	_, err := pipe.Exec(ctx)
	return err
}
