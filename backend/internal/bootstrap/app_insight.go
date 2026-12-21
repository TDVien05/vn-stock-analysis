package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	insightpg "stock-analysis/backend/internal/insight/adapter/out/postgres"
	insightredis "stock-analysis/backend/internal/insight/adapter/out/redis"
	insight "stock-analysis/backend/internal/insight/application"
	insightdomain "stock-analysis/backend/internal/insight/domain"
	insightout "stock-analysis/backend/internal/insight/port/out"
	marketapp "stock-analysis/backend/internal/market/application"
	marketdomain "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/objectstore"
	"stock-analysis/backend/internal/platform/openrouter"
)

// The insight feature reads the other features only through its own ports; the adapters below are
// where they meet.

// dailyCandles reads the market feature's cached daily bars (never DNSE). Asking for a symbol also
// "touches" it like opening /stocks/{symbol}: the symbol is queued in Redis so the worker tracks it again.
type dailyCandles struct {
	q      *marketapp.Query
	stocks *marketapp.StockQuery
}

func (d dailyCandles) Daily(ctx context.Context, symbol string) (insightdomain.History, error) {
	_, _ = d.stocks.Stock(ctx, symbol) // best effort; only queues the symbol
	return d.history(ctx, "STOCK", symbol, "1D")
}

// Index is the VN-Index daily history; no data is an empty history.
func (d dailyCandles) Index(ctx context.Context) (insightdomain.History, error) {
	return d.history(ctx, "INDEX", "VNINDEX", "1D")
}

// Intraday is the 15-minute history the worker keeps for every tracked stock; nothing cached is an empty history.
func (d dailyCandles) Intraday(ctx context.Context, symbol string) (insightdomain.History, error) {
	return d.history(ctx, "STOCK", symbol, "15")
}

func (d dailyCandles) history(ctx context.Context, typ, symbol, res string) (insightdomain.History, error) {
	s, err := d.q.Series(ctx, typ, symbol, res)
	if errors.Is(err, marketdomain.ErrNoData) {
		return insightdomain.History{}, nil
	}
	if err != nil {
		return insightdomain.History{}, err
	}
	out := make([]insightdomain.Candle, len(s.Candles))
	for i, c := range s.Candles {
		out[i] = insightdomain.Candle{Time: c.Time, Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume}
	}
	return insightdomain.History{Candles: out, FetchedAt: s.FetchedAt}, nil
}

// marketClock tells the insight feature where the market is: the calendar status plus the newest cached
// VNINDEX daily bar, which names the last real session (the calendar only lists dates from today on).
type marketClock struct {
	status *marketapp.MarketStatus
	q      *marketapp.Query
}

func (m marketClock) Clock(ctx context.Context) (insightdomain.MarketClock, error) {
	st, err := m.status.Status(ctx)
	if err != nil {
		return insightdomain.MarketClock{}, err
	}
	c := insightdomain.MarketClock{
		Now:           time.Now(),
		CalendarKnown: !st.FetchedAt.IsZero(),
		PhaseKnown:    st.Phase != marketdomain.PhaseUnknown,
		Trading:       st.Phase.Trading() || st.Phase == marketdomain.PhaseLunch,
	}
	switch st.Phase {
	case marketdomain.PhaseOpeningAuction, marketdomain.PhaseContinuous, marketdomain.PhaseLunch,
		marketdomain.PhaseClosingAuction, marketdomain.PhaseHalted, marketdomain.PhaseClosed:
		c.Started = st.WorkingDay
	}
	idx, err := m.q.Series(ctx, "INDEX", "VNINDEX", "1D")
	if err != nil && !errors.Is(err, marketdomain.ErrNoData) {
		return insightdomain.MarketClock{}, err
	}
	if n := len(idx.Candles); n > 0 {
		c.LastSession, c.LastSessionFetched = idx.Candles[n-1].Time, idx.FetchedAt
	}
	return c, nil
}

// insightChat adapts the shared OpenRouter chat client and translates its errors.
type insightChat struct{ c *openrouter.Client }

func (a insightChat) Configured() bool { return a.c.Configured() }

func (a insightChat) Complete(ctx context.Context, system, user string) (insightout.Reply, error) {
	r, err := a.c.Complete(ctx, system, user)
	if err != nil {
		if errors.Is(err, openrouter.ErrNotConfigured) {
			return insightout.Reply{}, insightdomain.ErrLLMNotConfigured
		}
		return insightout.Reply{}, fmt.Errorf("%w: %v", insightdomain.ErrLLMFailed, err)
	}
	return insightout.Reply{
		Text: r.Text, Model: r.Model, PromptTokens: r.PromptTokens,
		CompletionTokens: r.CompletionTokens, CostUSD: r.CostUSD,
	}, nil
}

func newInsight(pool *pgxpool.Pool, rdb *goredis.Client, cfg config.Config, chat *openrouter.Client, market *marketapp.Query,
	stocks *marketapp.StockQuery, status *marketapp.MarketStatus, log *slog.Logger) (*insight.Service, error) {
	st := cfg.Storage
	// The client does not contact MinIO until the first picture, so the API starts while MinIO is down.
	files, err := objectstore.New(objectstore.Config{
		Endpoint: st.Endpoint, AccessKey: st.AccessKey, SecretKey: st.SecretKey, UseSSL: st.UseSSL, Bucket: cfg.InsightBucket,
	})
	if err != nil {
		return nil, err
	}
	return insight.NewService(insight.Deps{
		Candles: dailyCandles{market, stocks},
		Clock:   marketClock{status, market},
		Chat:    insightChat{chat},
		Cache:   insightredis.NewCache(rdb),
		Store:   insightpg.NewRepository(pool),
		Files:   files,
		Log:     log,
	}), nil
}

// NewInsightChat is the insight chat model built from the same config as the API, for cmd/ai-eval.
func NewInsightChat(llm config.LLM) (insightout.Chat, error) {
	c, err := newChatClient(llm)
	if err != nil {
		return nil, err
	}
	return insightChat{c}, nil
}
