package bootstrap

import (
	"context"
	"errors"
	goredis "github.com/redis/go-redis/v9"
	"log/slog"
	"stock-analysis/backend/internal/market/adapter/out/dnse"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	market "stock-analysis/backend/internal/market/application"
	"stock-analysis/backend/internal/platform/config"
	"time"
)

// The dashboard draws its 1W and 1M ranges from 15-minute index bars. They are polled over REST
// (through the shared rate limiter): every MARKET_INTRADAY_POLL while trading, else with the other candles.
const (
	intradayResolution = "15"
	intradayLookback   = 40 * 24 * time.Hour // a calendar month plus holidays
)

// RunWorker keeps market data in Redis fresh from DNSE until ctx is cancelled.
// It is the only process that talks to DNSE (CLAUDE.md); run a single instance.
func RunWorker(ctx context.Context, cfg config.WorkerConfig, log *slog.Logger) error {
	dcfg, err := dnse.LoadConfig()
	if err != nil {
		return err
	}
	if dcfg.RequireCredentials() != nil {
		log.Warn("DNSE_API_KEY / DNSE_API_SECRET not set: market-data worker is idle")
		<-ctx.Done()
		return nil
	}
	client, err := dnse.NewClient(dcfg, log)
	if err != nil {
		return err
	}
	rdb := goredis.NewClient(&goredis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
	defer rdb.Close()

	syncer := market.NewSyncer(client, marketredis.NewMarketCache(rdb), cfg.MarketCacheTTL)
	series := make([]market.SeriesSpec, 0, len(cfg.MarketIndices))
	for _, name := range cfg.MarketIndices {
		series = append(series, market.SeriesSpec{
			Type: "INDEX", Symbol: name, Resolution: "1D", Lookback: time.Duration(cfg.MarketHistoryDays) * 24 * time.Hour,
		})
	}
	intraday := make([]market.SeriesSpec, 0, len(cfg.MarketIndices))
	for _, name := range cfg.MarketIndices {
		intraday = append(intraday, market.SeriesSpec{
			Type: "INDEX", Symbol: name, Resolution: intradayResolution, Lookback: intradayLookback,
		})
	}
	log.Info("market-data worker started", "dnse_env", dcfg.Env, "indices", cfg.MarketIndices)

	// Working days and the trading session decide how often to poll; load them before the first poll.
	cal := market.NewCalendar(client, marketredis.NewCalendarCache(rdb), calendarTTL)
	syncCalendar(ctx, cal, log, true, true)
	go runCalendar(ctx, cfg, cal, log)

	var streamer *dnse.Streamer
	if cfg.MarketStreamEnabled {
		if streamer, err = startStream(ctx, cfg, dcfg, rdb, cal, log); err != nil {
			return err
		}
	}

	go runStocks(ctx, cfg, client, cal, streamer, rdb, log)
	go runEOD(ctx, cfg, client, cal, rdb, log)
	go runLong(ctx, client, cal, rdb, log)
	go runCorporate(ctx, cfg, client, rdb, log)

	syncIndices := func() {
		for _, name := range cfg.MarketIndices {
			start := time.Now()
			err := run(ctx, func(c context.Context) error { return syncer.SyncIndex(c, name) })
			logSync(log, "index", name, start, err)
		}
	}
	syncSeries := func(specs []market.SeriesSpec) {
		for _, s := range specs {
			start := time.Now()
			err := run(ctx, func(c context.Context) error { return syncer.SyncSeries(c, s) })
			logSync(log, "ohlc "+s.Resolution, s.Symbol, start, err)
		}
	}

	syncIndices()
	syncSeries(series)
	syncSeries(intraday)
	nextIntraday := time.Now().Add(intradayInterval(cfg, cal))
	nextIndex := time.Now().Add(indexInterval(cfg, cal))
	nextSeries := time.Now().Add(cfg.OHLCPoll)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Info("market-data worker stopped")
			return nil
		case now := <-tick.C:
			if !now.Before(nextIndex) {
				syncIndices()
				nextIndex = time.Now().Add(indexInterval(cfg, cal))
			}
			if !now.Before(nextSeries) {
				syncSeries(series)
				nextSeries = time.Now().Add(cfg.OHLCPoll)
			}
			if !now.Before(nextIntraday) {
				syncSeries(intraday)
				nextIntraday = time.Now().Add(intradayInterval(cfg, cal))
			}
		}
	}
}

func indexInterval(cfg config.WorkerConfig, cal *market.Calendar) time.Duration {
	if cal.Trading(time.Now()) {
		return cfg.IndexPollTrading
	}
	return cfg.IndexPollIdle
}

func intradayInterval(cfg config.WorkerConfig, cal *market.Calendar) time.Duration {
	if cal.Trading(time.Now()) {
		return cfg.IntradayPoll
	}
	return cfg.OHLCPoll
}

func run(ctx context.Context, f func(context.Context) error) error {
	c, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return f(c)
}

// logSync logs outcome only: status and code for DNSE errors, never request details or credentials.
func logSync(log *slog.Logger, kind, symbol string, start time.Time, err error) {
	attrs := []any{"kind", kind, "symbol", symbol, "ms", time.Since(start).Milliseconds()}
	var ae *dnse.APIError
	switch {
	case err == nil:
		log.Info("market sync ok", attrs...)
	case errors.As(err, &ae):
		log.Error("market sync failed", append(attrs, "status", ae.Status, "code", ae.Code)...)
	default:
		log.Error("market sync failed", append(attrs, "err", err)...)
	}
}
