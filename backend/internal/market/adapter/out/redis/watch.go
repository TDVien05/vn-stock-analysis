package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

const (
	// WatchedKey is the contract with the watchlist feature: a sorted set, symbol -> number of users
	// watching it. The watchlist feature replaces it; the worker only reads it.
	WatchedKey = "mkt:watched"
	// AlertedKey is the same contract for the alert feature: symbol -> number of users with an active
	// price or volume alert on it. Both sets count as watched; scores add up.
	AlertedKey   = "mkt:alerted"
	streamingKey = "mkt:streaming"
)

// Watch implements out.WatchedSource and out.StreamingStore.
type Watch struct{ rdb *goredis.Client }

var (
	_ out.WatchedSource  = (*Watch)(nil)
	_ out.StreamingStore = (*Watch)(nil)
)

// NewWatch returns the Redis-backed watch adapter.
func NewWatch(rdb *goredis.Client) *Watch { return &Watch{rdb: rdb} }

// Watched reads the symbols users keep in watchlists or alert on: the union of both sets, scores summed.
func (w *Watch) Watched(ctx context.Context) ([]market.WatchedSymbol, error) {
	zs, err := w.rdb.ZUnionWithScores(ctx, goredis.ZStore{Keys: []string{WatchedKey, AlertedKey}, Aggregate: "SUM"}).Result()
	if err != nil {
		return nil, err
	}
	out := make([]market.WatchedSymbol, 0, len(zs))
	for _, z := range zs {
		if s, ok := z.Member.(string); ok {
			out = append(out, market.WatchedSymbol{Symbol: s, Watchers: int(z.Score)})
		}
	}
	return out, nil
}

// SaveStreaming replaces the set of symbols that receive realtime data.
func (w *Watch) SaveStreaming(ctx context.Context, symbols []string, ttl time.Duration) error {
	pipe := w.rdb.TxPipeline()
	pipe.Del(ctx, streamingKey)
	if len(symbols) > 0 {
		members := make([]any, len(symbols))
		for i, s := range symbols {
			members[i] = s
		}
		pipe.SAdd(ctx, streamingKey, members...)
		pipe.Expire(ctx, streamingKey, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// GetStreaming lists the symbols that receive realtime data.
func (w *Watch) GetStreaming(ctx context.Context) ([]string, error) {
	return w.rdb.SMembers(ctx, streamingKey).Result()
}
