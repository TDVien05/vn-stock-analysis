package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"

	market "stock-analysis/backend/internal/market/domain"
)

// WorkerConfig is what the market-data worker needs. DNSE_* settings are read by the dnse package.
type WorkerConfig struct {
	LogLevel      string `envconfig:"LOG_LEVEL" default:"info"`
	RedisAddr     string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	RedisPassword string `envconfig:"REDIS_PASSWORD"`
	RedisDB       int    `envconfig:"REDIS_DB" default:"0"`

	// Indices to keep fresh (DNSE index names) and the daily-candle history kept for charts.
	MarketIndices     []string      `envconfig:"MARKET_INDICES" default:"VNINDEX,HNX,UPCOM"`
	MarketHistoryDays int           `envconfig:"MARKET_HISTORY_DAYS" default:"400"`
	IndexPollTrading  time.Duration `envconfig:"MARKET_INDEX_POLL_TRADING" default:"30s"`
	IndexPollIdle     time.Duration `envconfig:"MARKET_INDEX_POLL_IDLE" default:"10m"`
	OHLCPoll          time.Duration `envconfig:"MARKET_OHLC_POLL" default:"15m"`
	IntradayPoll      time.Duration `envconfig:"MARKET_INTRADAY_POLL" default:"1m"` // 15-minute index bars, while trading
	MarketCacheTTL    time.Duration `envconfig:"MARKET_CACHE_TTL" default:"168h"`

	// Stocks to track one by one (price, order book, matches, foreign trading, daily chart). Max 50.
	MarketSymbols        []string      `envconfig:"MARKET_SYMBOLS"`
	StockLivePollTrading time.Duration `envconfig:"MARKET_STOCK_POLL_TRADING" default:"60s"`
	StockLivePollIdle    time.Duration `envconfig:"MARKET_STOCK_POLL_IDLE" default:"10m"`
	StockStaticPoll      time.Duration `envconfig:"MARKET_STOCK_STATIC_POLL" default:"30m"`
	// 15-minute bars of every tracked stock (same-time volume comparison of the AI reading), while trading.
	StockIntradayPoll time.Duration `envconfig:"MARKET_STOCK_INTRADAY_POLL" default:"15m"`

	// Full symbol listing (HOSE/HNX/UPCOM stocks and ETFs) for search, and symbols tracked on demand
	// while users view them. Dynamic symbols use REST polling only, not the WebSocket.
	CatalogPoll    time.Duration `envconfig:"MARKET_CATALOG_POLL" default:"24h"`
	DynamicMax     int           `envconfig:"MARKET_DYNAMIC_MAX" default:"20"`
	DynamicIdleTTL time.Duration `envconfig:"MARKET_DYNAMIC_TTL" default:"30m"`

	// Symbols users keep in watchlists get realtime data. StreamMaxSymbols is the total WebSocket stock
	// budget (MARKET_SYMBOLS first). DNSE allows 200 streams per user and a stock uses 3 (tick,
	// top_price, ohlc), so 50 stays inside it; more needs DNSE's approval. Watched symbols that do not
	// fit are polled over REST only. WatchMax caps how many watched symbols are tracked at all.
	StreamMaxSymbols int `envconfig:"MARKET_STREAM_MAX_SYMBOLS" default:"50"`
	WatchMax         int `envconfig:"MARKET_WATCH_MAX" default:"100"`

	// Trading calendar: working dates (GET /market/working-dates) and the board session
	// (GET /market/trading-session). They decide when to poll fast and when the market is "open".
	SessionPoll      time.Duration `envconfig:"MARKET_SESSION_POLL" default:"30s"`
	WorkingDatesPoll time.Duration `envconfig:"MARKET_WORKING_DATES_POLL" default:"6h"`

	// Realtime WebSocket feed. REST polling above keeps running as backfill and fallback.
	MarketStreamEnabled    bool   `envconfig:"MARKET_STREAM_ENABLED" default:"true"`
	MarketStreamResolution string `envconfig:"MARKET_STREAM_RESOLUTION" default:"1D"`

	// End-of-day sweep: one daily-OHLC call per listed symbol, only outside trading hours, at most this many
	// calls per hour (shared DNSE rate limiter). 0 turns it off.
	EODPerHour int `envconfig:"MARKET_EOD_PER_HOUR" default:"600"`

	// Upcoming dividend and shareholder-meeting events (GET /market/corporate-actions), one cheap call.
	CorporatePoll time.Duration `envconfig:"MARKET_CORPORATE_POLL" default:"6h"`
}

// LoadWorker reads the worker configuration.
func LoadWorker() (WorkerConfig, error) {
	var c WorkerConfig
	if err := envconfig.Process("", &c); err != nil {
		return c, fmt.Errorf("load worker config: %w", err)
	}
	if c.IndexPollTrading < 5*time.Second || c.IndexPollIdle < c.IndexPollTrading || c.OHLCPoll < time.Minute || c.IntradayPoll < time.Minute {
		return c, fmt.Errorf("poll intervals too short (index >= 5s, idle >= trading, ohlc >= 1m)")
	}
	syms, err := normalizeSymbols(c.MarketSymbols)
	if err != nil {
		return c, err
	}
	c.MarketSymbols = syms
	if c.StockLivePollTrading < 15*time.Second || c.StockLivePollIdle < c.StockLivePollTrading || c.StockStaticPoll < 5*time.Minute {
		return c, fmt.Errorf("stock poll intervals too short (live >= 15s, idle >= live, static >= 5m)")
	}
	if c.StockIntradayPoll < 5*time.Minute {
		return c, fmt.Errorf("MARKET_STOCK_INTRADAY_POLL must be >= 5m")
	}
	if c.CatalogPoll < time.Hour || c.DynamicMax < 0 || c.DynamicMax > 30 || c.DynamicIdleTTL < time.Minute {
		return c, fmt.Errorf("catalog poll >= 1h, dynamic max 0-30, dynamic ttl >= 1m")
	}
	if c.StreamMaxSymbols < len(c.MarketSymbols) || c.StreamMaxSymbols > maxTrackedSymbols || c.WatchMax < 0 || c.WatchMax > 200 {
		return c, fmt.Errorf("MARKET_STREAM_MAX_SYMBOLS must be between the number of MARKET_SYMBOLS and %d; MARKET_WATCH_MAX 0-200", maxTrackedSymbols)
	}
	if c.SessionPoll < 10*time.Second || c.WorkingDatesPoll < time.Hour {
		return c, fmt.Errorf("MARKET_SESSION_POLL must be >= 10s and MARKET_WORKING_DATES_POLL >= 1h")
	}
	if c.EODPerHour < 0 || c.EODPerHour > 3000 {
		return c, fmt.Errorf("MARKET_EOD_PER_HOUR must be 0-3000")
	}
	if c.CorporatePoll < time.Hour {
		return c, fmt.Errorf("MARKET_CORPORATE_POLL must be >= 1h")
	}
	return c, nil
}

// maxTrackedSymbols keeps REST polling and WebSocket subscriptions well inside DNSE's limits.
const maxTrackedSymbols = 50

func normalizeSymbols(in []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.ToUpper(strings.TrimSpace(s))
		if s == "" || seen[s] {
			continue
		}
		if !market.ValidSymbol(s) {
			return nil, fmt.Errorf("MARKET_SYMBOLS has an invalid symbol %q", s)
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) > maxTrackedSymbols {
		return nil, fmt.Errorf("MARKET_SYMBOLS has %d symbols; the limit is %d", len(out), maxTrackedSymbols)
	}
	return out, nil
}
