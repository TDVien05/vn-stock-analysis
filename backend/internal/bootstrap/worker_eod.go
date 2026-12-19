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
	"stock-analysis/backend/internal/platform/config"
)

const (
	eodIdleWait  = 5 * time.Minute // nothing to do, or the clock/target is not ready
	eodBlockWait = time.Minute     // inside trading hours
	eodPause     = 5 * time.Minute // after a provider rate-limit answer
)

// runEOD sweeps the whole listing once per trading day, after the close, slowly: one daily-OHLC call per
// symbol through the shared client (and its rate limiter), at most MARKET_EOD_PER_HOUR per hour.
func runEOD(ctx context.Context, cfg config.WorkerConfig, client *dnse.Client, cal *market.Calendar, rdb *goredis.Client, log *slog.Logger) {
	if cfg.EODPerHour <= 0 {
		log.Info("end-of-day sweep disabled")
		return
	}
	syncer := market.NewEODSyncer(client, marketredis.NewEODStore(rdb), marketredis.NewCatalog(rdb), marketredis.NewMarketCache(rdb))
	pace := time.Hour / time.Duration(cfg.EODPerHour)
	var sweeping bool
	var done, failed int
	for {
		wait := pace
		now := time.Now()
		if !domain.EODAllowed(now, cal.Trading(now), cal.IsWorkingDay(now)) {
			wait = eodBlockWait
		} else if target, err := syncer.Target(ctx); err != nil || target == "" {
			if err != nil {
				log.Error("end-of-day target failed", "err", err)
			}
			wait = eodIdleWait
		} else if sym, left, err := syncer.Next(ctx, target); sym == "" || err != nil {
			if err != nil {
				log.Error("end-of-day plan failed", "err", err)
			} else if sweeping {
				log.Info("end-of-day sweep finished", "target", target, "done", done, "failed", failed)
			}
			sweeping = false
			wait = eodIdleWait
		} else {
			if !sweeping {
				sweeping, done, failed = true, 0, 0
				log.Info("end-of-day sweep started", "target", target, "symbols", left)
			}
			err := run(ctx, func(c context.Context) error { return syncer.SyncOne(c, sym, target) })
			switch {
			case err == nil:
				if done++; done%100 == 0 {
					log.Info("end-of-day sweep progress", "target", target, "done", done, "left", left-1)
				}
			case errors.Is(err, domain.ErrRateLimited):
				log.Warn("end-of-day sweep paused: provider rate limit", "wait", eodPause)
				wait = eodPause
			case ctx.Err() != nil:
				return
			default:
				failed++
				var ae *dnse.APIError
				if errors.As(err, &ae) {
					log.Warn("end-of-day fetch failed", "symbol", sym, "status", ae.Status, "code", ae.Code)
				} else {
					log.Warn("end-of-day fetch failed", "symbol", sym, "err", err)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
