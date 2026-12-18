package out

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// MarketDataSource is an upstream market-data provider (DNSE today). Only workers call it.
type MarketDataSource interface {
	// LatestIndex returns the newest snapshot of an index, or market.ErrNoData.
	LatestIndex(ctx context.Context, name string) (market.IndexSnapshot, error)
	OHLC(ctx context.Context, typ, symbol, resolution string, from, to time.Time) ([]market.Candle, error)
}

// MarketCache keeps the latest market data for the API to read (cache only, no upstream calls).
type MarketCache interface {
	SaveIndex(ctx context.Context, s market.IndexSnapshot, ttl time.Duration) error
	GetIndex(ctx context.Context, name string) (market.IndexSnapshot, error)
	SaveSeries(ctx context.Context, s market.Series, ttl time.Duration) error
	GetSeries(ctx context.Context, typ, symbol, resolution string) (market.Series, error)
}
