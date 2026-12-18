package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// MarketCache implements out.MarketCache.
// Keys: mkt:index:{name} and mkt:ohlc:{type}:{symbol}:{resolution}.
type MarketCache struct{ rdb *goredis.Client }

var _ out.MarketCache = (*MarketCache)(nil)

// NewMarketCache returns a Redis market cache.
func NewMarketCache(rdb *goredis.Client) *MarketCache { return &MarketCache{rdb: rdb} }

func indexKey(name string) string { return "mkt:index:" + name }

func seriesKey(typ, symbol, res string) string { return "mkt:ohlc:" + typ + ":" + symbol + ":" + res }

// SaveIndex stores the snapshot.
func (c *MarketCache) SaveIndex(ctx context.Context, s market.IndexSnapshot, ttl time.Duration) error {
	return c.set(ctx, indexKey(s.Name), s, ttl)
}

// GetIndex reads the snapshot or returns market.ErrNoData.
func (c *MarketCache) GetIndex(ctx context.Context, name string) (market.IndexSnapshot, error) {
	var s market.IndexSnapshot
	return s, c.get(ctx, indexKey(name), &s)
}

// SaveSeries stores candles.
func (c *MarketCache) SaveSeries(ctx context.Context, s market.Series, ttl time.Duration) error {
	return c.set(ctx, seriesKey(s.Type, s.Symbol, s.Resolution), s, ttl)
}

// GetSeries reads candles or returns market.ErrNoData.
func (c *MarketCache) GetSeries(ctx context.Context, typ, symbol, res string) (market.Series, error) {
	var s market.Series
	return s, c.get(ctx, seriesKey(typ, symbol, res), &s)
}

func (c *MarketCache) set(ctx context.Context, key string, v any, ttl time.Duration) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *MarketCache) get(ctx context.Context, key string, v any) error {
	b, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return market.ErrNoData
	}
	if err != nil {
		return fmt.Errorf("redis get %s: %w", key, err)
	}
	return json.Unmarshal(b, v)
}
