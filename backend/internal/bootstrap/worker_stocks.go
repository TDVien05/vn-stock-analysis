package bootstrap

import (
	"context"
	"errors"
	goredis "github.com/redis/go-redis/v9"
	"log/slog"
	"slices"
	"stock-analysis/backend/internal/market/adapter/out/dnse"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	market "stock-analysis/backend/internal/market/application"
	"stock-analysis/backend/internal/platform/config"
	"time"
)

// runStocks keeps every tracked symbol fresh: static info and limits, matches / order book /
// foreign trading, and the daily chart. All REST calls share the client's rate limiter.
// Tracked = MARKET_SYMBOLS plus the symbols users are viewing right now (dynamic, REST only, capped).
// Watched = symbols in users' watchlists: realtime while they fit the WebSocket budget, REST otherwise.
// streamer is nil when the stream is disabled.
func runStocks(ctx context.Context, cfg config.WorkerConfig, client *dnse.Client, cal *market.Calendar, streamer *dnse.Streamer, rdb *goredis.Client, log *slog.Logger) {
	cache := marketredis.NewStockCache(rdb)
	catalog := marketredis.NewCatalog(rdb)
	stocks := market.NewStockSyncer(client, cache, cfg.MarketCacheTTL)
	listing := market.NewCatalogSyncer(client, catalog, cfg.CatalogPoll*2)
	tracker := market.NewTracker(catalog, cfg.DynamicMax, cfg.DynamicIdleTTL)
	series := market.NewSyncer(client, marketredis.NewMarketCache(rdb), cfg.MarketCacheTTL)
	lookback := time.Duration(cfg.MarketHistoryDays) * 24 * time.Hour
	const weeklyLookback = 3 * 365 * 24 * time.Hour

	watchRedis := marketredis.NewWatch(rdb)
	var (
		dynamic   []string
		plan      market.Plan
		streaming []string
	)
	all := func() []string {
		return append(append(append([]string{}, cfg.MarketSymbols...), plan.Watched()...), dynamic...)
	}
	// The list the API shows expires (so a dead worker stops claiming realtime): write it on every
	// refresh, not only when the plan changes.
	saveStreaming := func() {
		if err := watchRedis.SaveStreaming(ctx, streaming, 10*time.Minute); err != nil {
			log.Error("save streaming symbols failed", "err", err)
		}
	}
	// refreshWatched re-reads watchlists, splits them between realtime and REST-only, and moves the
	// WebSocket subscription. It returns the watched symbols that were not tracked before.
	refreshWatched := func() (added []string) {
		w, err := watchRedis.Watched(ctx)
		if err != nil {
			log.Error("read watched symbols failed", "err", err) // keep the previous plan
			return nil
		}
		next := market.PlanWatched(cfg.MarketSymbols, w, cfg.StreamMaxSymbols, cfg.WatchMax)
		for _, s := range next.Watched() {
			if !slices.Contains(plan.Watched(), s) {
				added = append(added, s)
			}
		}
		if slices.Equal(next.Realtime, plan.Realtime) && slices.Equal(next.WatchedREST, plan.WatchedREST) && streaming != nil {
			saveStreaming()
			return added
		}
		plan = next
		if streamer != nil {
			streamer.SetSymbols(plan.Realtime)
			streaming = slices.Clone(plan.Realtime)
		} else {
			streaming = []string{}
		}
		saveStreaming()
		log.Info("watched symbols changed", "realtime", len(plan.WatchedRealtime), "rest_only", len(plan.WatchedREST), "added", len(added))
		return added
	}

	each := func(kind string, syms []string, f func(context.Context, string) error) {
		for _, sym := range syms {
			if ctx.Err() != nil {
				return
			}
			start := time.Now()
			err := run(ctx, func(c context.Context) error { return f(c, sym) })
			logSync(log, kind, sym, start, err)
		}
	}
	publish := func() {
		if err := stocks.PublishSymbols(ctx, all()); err != nil {
			log.Error("publish tracked symbols failed", "err", err)
		}
	}
	static := func(syms []string) { each("stock-static", syms, stocks.SyncStatic) }
	live := func(syms []string) { each("stock-live", syms, stocks.SyncLive) }
	ohlc := func(syms []string) {
		each("stock-ohlc", syms, func(c context.Context, sym string) error {
			// Daily bars for the chart and weekly bars for the week timeframe. DNSE offers no
			// monthly or yearly resolution. Weekly keeps three years so the indicators warm up.
			return errors.Join(
				series.SyncSeries(c, market.SeriesSpec{Type: "STOCK", Symbol: sym, Resolution: "1D", Lookback: lookback}),
				series.SyncSeries(c, market.SeriesSpec{Type: "STOCK", Symbol: sym, Resolution: "1W", Lookback: weeklyLookback}),
			)
		})
	}
	// 15-minute bars: the AI reading compares today's volume with the same time of earlier sessions.
	// One call per symbol; the series is replaced from the lookback each time, so it never grows.
	intraday := func(syms []string) {
		each("stock-ohlc15", syms, func(c context.Context, sym string) error {
			return series.SyncSeries(c, market.SeriesSpec{Type: "STOCK", Symbol: sym, Resolution: intradayResolution, Lookback: intradayLookback})
		})
	}
	syncCatalog := func() {
		start := time.Now()
		var n int
		err := run(ctx, func(c context.Context) (err error) { n, err = listing.Sync(c); return })
		logSync(log, "catalog", "all", start, err)
		if err == nil {
			log.Info("symbol catalog synced", "symbols", n)
		}
	}
	// refreshDynamic starts tracking newly requested symbols right away and drops idle ones.
	refreshDynamic := func() {
		watchedAdded := refreshWatched()
		want, err := tracker.Dynamic(ctx, append(slices.Clone(cfg.MarketSymbols), plan.Watched()...))
		if err != nil {
			log.Error("read track requests failed", "err", err)
			want = dynamic // keep the on-demand symbols; still sync new watched ones
		}
		if slices.Equal(want, dynamic) {
			if len(watchedAdded) > 0 {
				publish()
				static(watchedAdded)
				live(watchedAdded)
				ohlc(watchedAdded)
				intraday(watchedAdded)
			}
			return
		}
		added := slices.Clone(watchedAdded)
		for _, s := range want {
			if !slices.Contains(dynamic, s) && !slices.Contains(added, s) {
				added = append(added, s)
			}
		}
		dynamic = want
		publish() // the API answers "pending" until data lands, then the real view
		log.Info("dynamic symbols changed", "added", added, "total", len(want))
		static(added)
		live(added)
		ohlc(added)
		intraday(added)
	}
	liveInterval := func() time.Duration {
		if cal.Trading(time.Now()) {
			return cfg.StockLivePollTrading
		}
		return cfg.StockLivePollIdle
	}

	log.Info("stock tracking started", "symbols", cfg.MarketSymbols, "dynamic_max", cfg.DynamicMax)
	refreshWatched()
	publish()
	if !listing.HasCatalog(ctx) {
		syncCatalog() // first start: search needs the listing
	}
	static(all())
	live(all())
	ohlc(all())
	intraday(all())
	nextCatalog := time.Now().Add(cfg.CatalogPoll)
	nextStatic := time.Now().Add(cfg.StockStaticPoll)
	nextLive := time.Now().Add(liveInterval())
	nextOHLC := time.Now().Add(cfg.OHLCPoll)
	nextIntraday := time.Now().Add(cfg.StockIntradayPoll)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	polls := 0
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			if polls++; polls%5 == 0 {
				refreshDynamic() // watched symbols first, then on-demand ones
			}
			if !now.Before(nextCatalog) {
				syncCatalog()
				nextCatalog = time.Now().Add(cfg.CatalogPoll)
			}
			if !now.Before(nextStatic) {
				publish()
				static(all())
				nextStatic = time.Now().Add(cfg.StockStaticPoll)
			}
			if !now.Before(nextLive) {
				live(all())
				nextLive = time.Now().Add(liveInterval())
			}
			if !now.Before(nextOHLC) {
				ohlc(all())
				nextOHLC = time.Now().Add(cfg.OHLCPoll)
			}
			if !now.Before(nextIntraday) {
				if cal.Trading(time.Now()) {
					intraday(all())
				}
				nextIntraday = time.Now().Add(cfg.StockIntradayPoll)
			}
		}
	}
}
