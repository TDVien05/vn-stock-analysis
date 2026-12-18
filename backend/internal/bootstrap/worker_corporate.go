package bootstrap

import (
	"context"
	"log/slog"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/market/adapter/out/dnse"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	market "stock-analysis/backend/internal/market/application"
	"stock-analysis/backend/internal/platform/config"
)

const (
	corporateTTL   = 72 * time.Hour
	corporateRetry = 30 * time.Minute // after a failed sync
)

// runCorporate syncs upcoming corporate events at start and every MARKET_CORPORATE_POLL.
func runCorporate(ctx context.Context, cfg config.WorkerConfig, client *dnse.Client, rdb *goredis.Client, log *slog.Logger) {
	syncer := market.NewCorporateSyncer(client, marketredis.NewCorporateCache(rdb), corporateTTL)
	for {
		start := time.Now()
		err := run(ctx, syncer.Sync)
		logSync(log, "corporate", "all", start, err)
		wait := cfg.CorporatePoll
		if err != nil {
			wait = min(wait, corporateRetry)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
