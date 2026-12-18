package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/market/adapter/out/dnse"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	market "stock-analysis/backend/internal/market/application"
	domain "stock-analysis/backend/internal/market/domain"
)

const (
	longIdleWait = 10 * time.Second // nothing due: look again soon so a newly opened symbol gets its chart
	longPause    = 5 * time.Minute  // after a provider rate-limit answer
	longTimeout  = 10 * time.Minute // one symbol: about ten yearly calls, one second apart at least
)

// runLong keeps the monthly series (the 1M and 1Y charts) of every tracked stock, one symbol at a time.
// All calls go through the shared client and its rate limiter.
func runLong(ctx context.Context, client *dnse.Client, cal *market.Calendar, rdb *goredis.Client, log *slog.Logger) {
	syncer := market.NewLongSyncer(client, marketredis.NewStockCache(rdb), marketredis.NewMarketCache(rdb))
	for {
		wait := longIdleWait
		now := time.Now()
		refresh := domain.EODAllowed(now, cal.Trading(now), cal.IsWorkingDay(now))
		sym, err := syncer.Next(ctx, refresh)
		switch {
		case err != nil:
			log.Error("long history plan failed", "err", err)
		case sym != "":
			start := time.Now()
			c, cancel := context.WithTimeout(ctx, longTimeout)
			err := syncer.SyncOne(c, sym)
			cancel()
			logSync(log, "ohlc 1M", sym, start, err)
			if errors.Is(err, domain.ErrRateLimited) {
				log.Warn("long history paused: provider rate limit", "wait", longPause)
				wait = longPause
			} else {
				wait = 0
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
