package bootstrap

import (
	"context"
	goredis "github.com/redis/go-redis/v9"
	"log/slog"
	"stock-analysis/backend/internal/market/adapter/out/dnse"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	market "stock-analysis/backend/internal/market/application"
	domain "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/platform/config"
	"sync/atomic"
	"time"
)

// startStream runs the DNSE WebSocket feed in the background: cache, then broadcast every update.
func startStream(ctx context.Context, cfg config.WorkerConfig, dcfg dnse.Config, rdb *goredis.Client, cal *market.Calendar, log *slog.Logger) (*dnse.Streamer, error) {
	streamer, err := dnse.NewStreamer(dcfg, log)
	if err != nil {
		return nil, err
	}
	if dcfg.Env == dnse.EnvSandbox {
		log.Warn("DNSE documents the market-data WebSocket for production only; the sandbox may send no data")
	}
	ing := market.NewIngestor(marketredis.NewMarketCache(rdb), marketredis.NewMarketPublisher(rdb), cfg.MarketCacheTTL).
		WithStocks(marketredis.NewStockCache(rdb))
	spec := domain.StreamSpec{Indices: cfg.MarketIndices, Symbols: cfg.MarketSymbols, CandleResolution: cfg.MarketStreamResolution}

	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	go func() {
		err := streamer.Run(ctx, spec, func(e domain.Event) {
			last.Store(time.Now().UnixNano())
			if err := ing.Handle(ctx, e); err != nil {
				log.Error("stream ingest failed", "kind", e.Kind, "err", err)
			}
		})
		if err != nil {
			log.Error("dnse stream stopped", "err", err)
		}
	}()
	// Warn when ticks stop during trading hours (CLAUDE.md).
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-t.C:
				silent := now.Sub(time.Unix(0, last.Load()))
				if cal.Continuous(now) && silent > 2*time.Minute {
					log.Warn("no market stream data during trading hours", "silent_for", silent.Round(time.Second))
				}
			}
		}
	}()
	log.Info("market stream started", "indices", cfg.MarketIndices, "resolution", cfg.MarketStreamResolution)
	return streamer, nil
}
