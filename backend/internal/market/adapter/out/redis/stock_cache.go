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

// StockCache implements out.StockCache.
// Keys: mkt:inst|secdef|stats|quote|foreign:{SYMBOL} (JSON), mkt:trades:{SYMBOL} (list, newest first),
// mkt:symbols (JSON list of tracked symbols).
type StockCache struct{ rdb *goredis.Client }

var _ out.StockCache = (*StockCache)(nil)

// NewStockCache returns a Redis stock cache.
func NewStockCache(rdb *goredis.Client) *StockCache { return &StockCache{rdb: rdb} }

const symbolsKey = "mkt:symbols"

func stockKey(kind, symbol string) string { return "mkt:" + kind + ":" + symbol }

func (c *StockCache) set(ctx context.Context, key string, v any, ttl time.Duration) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *StockCache) SaveInstrument(ctx context.Context, v market.Instrument, ttl time.Duration) error {
	return c.set(ctx, stockKey("inst", v.Symbol), v, ttl)
}
func (c *StockCache) SaveSecDef(ctx context.Context, v market.SecDef, ttl time.Duration) error {
	return c.set(ctx, stockKey("secdef", v.Symbol), v, ttl)
}
func (c *StockCache) SaveStats(ctx context.Context, v market.TradeStats, ttl time.Duration) error {
	return c.set(ctx, stockKey("stats", v.Symbol), v, ttl)
}
func (c *StockCache) SaveQuote(ctx context.Context, v market.Quote, ttl time.Duration) error {
	return c.set(ctx, stockKey("quote", v.Symbol), v, ttl)
}
func (c *StockCache) SaveForeign(ctx context.Context, v market.Foreign, ttl time.Duration) error {
	return c.set(ctx, stockKey("foreign", v.Symbol), v, ttl)
}

// ReplaceTrades overwrites the list atomically (newest first).
func (c *StockCache) ReplaceTrades(ctx context.Context, symbol string, trades []market.Trade, ttl time.Duration) error {
	if len(trades) == 0 {
		return nil
	}
	key := stockKey("trades", symbol)
	values := make([]any, len(trades))
	for i, t := range trades {
		b, err := json.Marshal(t)
		if err != nil {
			return err
		}
		values[i] = b
	}
	pipe := c.rdb.TxPipeline()
	pipe.Del(ctx, key)
	pipe.RPush(ctx, key, values...)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

// AddTrade pushes one match to the front and trims the list.
func (c *StockCache) AddTrade(ctx context.Context, symbol string, t market.Trade, max int, ttl time.Duration) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	key := stockKey("trades", symbol)
	pipe := c.rdb.Pipeline()
	pipe.LPush(ctx, key, b)
	pipe.LTrim(ctx, key, 0, int64(max-1))
	pipe.Expire(ctx, key, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

func (c *StockCache) SaveSymbols(ctx context.Context, symbols []string, ttl time.Duration) error {
	return c.set(ctx, symbolsKey, symbols, ttl)
}

func (c *StockCache) GetSymbols(ctx context.Context) ([]string, error) {
	b, err := c.rdb.Get(ctx, symbolsKey).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, market.ErrNoData
	}
	if err != nil {
		return nil, fmt.Errorf("redis get %s: %w", symbolsKey, err)
	}
	var out []string
	return out, json.Unmarshal(b, &out)
}

// GetStock reads every cached part of one symbol in a single round trip.
func (c *StockCache) GetStock(ctx context.Context, symbol string) (market.StockView, error) {
	pipe := c.rdb.Pipeline()
	inst := pipe.Get(ctx, stockKey("inst", symbol))
	sec := pipe.Get(ctx, stockKey("secdef", symbol))
	stats := pipe.Get(ctx, stockKey("stats", symbol))
	quote := pipe.Get(ctx, stockKey("quote", symbol))
	foreign := pipe.Get(ctx, stockKey("foreign", symbol))
	trades := pipe.LRange(ctx, stockKey("trades", symbol), 0, -1)
	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, goredis.Nil) {
		return market.StockView{}, fmt.Errorf("redis read stock: %w", err)
	}

	v := market.StockView{Symbol: symbol}
	decode := func(cmd *goredis.StringCmd, dst any) bool {
		b, err := cmd.Bytes()
		return err == nil && json.Unmarshal(b, dst) == nil
	}
	var i market.Instrument
	if decode(inst, &i) {
		v.Instrument = &i
	}
	var sd market.SecDef
	if decode(sec, &sd) {
		v.SecDef = &sd
	}
	var st market.TradeStats
	if decode(stats, &st) {
		v.Stats = &st
	}
	var q market.Quote
	if decode(quote, &q) {
		v.Quote = &q
	}
	var f market.Foreign
	if decode(foreign, &f) {
		v.Foreign = &f
	}
	if items, err := trades.Result(); err == nil {
		for _, raw := range items {
			var t market.Trade
			if json.Unmarshal([]byte(raw), &t) == nil {
				v.Trades = append(v.Trades, t)
			}
		}
	}
	if v.Empty() {
		return v, market.ErrNoData
	}
	return v, nil
}
