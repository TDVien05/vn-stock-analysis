package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	insightdomain "stock-analysis/backend/internal/insight/domain"
	journalminio "stock-analysis/backend/internal/journal/adapter/out/minio"
	journalpg "stock-analysis/backend/internal/journal/adapter/out/postgres"
	journal "stock-analysis/backend/internal/journal/application"
	journaldomain "stock-analysis/backend/internal/journal/domain"
	journalout "stock-analysis/backend/internal/journal/port/out"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	marketapp "stock-analysis/backend/internal/market/application"
	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/openrouter"
	watchlistdomain "stock-analysis/backend/internal/watchlist/domain"
)

// journalSymbols checks journal tickers against the market listing.
type journalSymbols struct{ d catalogDirectory }

func (j journalSymbols) Exists(ctx context.Context, symbol string) (bool, error) {
	ok, err := j.d.Exists(ctx, symbol)
	if errors.Is(err, watchlistdomain.ErrCatalogUnavailable) {
		return false, journaldomain.ErrCatalogUnavailable
	}
	return ok, err
}

// journalPrices reads the cached last match. It does not ask the worker to track anything: a journal
// can hold more symbols than the worker's budget.
type journalPrices struct{ cache *marketredis.StockCache }

func (p journalPrices) Last(ctx context.Context, symbol string) (int64, bool) {
	v, err := p.cache.GetStock(ctx, symbol)
	if err != nil || v.Stats == nil || v.Stats.Price <= 0 {
		return 0, false
	}
	// Market prices are in thousands of VND; the journal keeps VND.
	return int64(math.Round(v.Stats.Price * 1000)), true
}

// journalChat adapts the OpenRouter chat client and translates its errors.
type journalChat struct{ c *openrouter.Client }

func (a journalChat) Configured() bool { return a.c.Configured() }

func (a journalChat) Complete(ctx context.Context, system, user string) (journalout.Reply, error) {
	r, err := a.c.Complete(ctx, system, user)
	if err != nil {
		if errors.Is(err, openrouter.ErrNotConfigured) {
			return journalout.Reply{}, journaldomain.ErrLLMNotConfigured
		}
		return journalout.Reply{}, fmt.Errorf("%w: %v", journaldomain.ErrLLMFailed, err)
	}
	return journalout.Reply{
		Text: r.Text, Model: r.Model, PromptTokens: r.PromptTokens,
		CompletionTokens: r.CompletionTokens, CostUSD: r.CostUSD,
	}, nil
}

// pastFigure is how a review states what happened: a percentage against the plan, or a date. Their digits
// would complete the shared guard's price rules ("mức cắt lỗ dự kiến 6%" reads like a stop price), so they
// are removed before the check. A share price stays and is still refused.
var pastFigure = regexp.MustCompile(`[+-]?[0-9]+([.,][0-9]+)?\s*%|[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}/[0-9]{1,2}(/[0-9]{2,4})?`)

func journalGuard(text string) int {
	return insightdomain.ContainsAdvice(pastFigure.ReplaceAllString(text, ""))
}

func newJournal(pool *pgxpool.Pool, rdb *goredis.Client, cfg config.Config, chat *openrouter.Client, catalog *marketapp.CatalogService, log *slog.Logger) (*journal.Service, error) {
	st := cfg.Storage
	files, err := journalminio.New(journalminio.Config{
		Endpoint: st.Endpoint, AccessKey: st.AccessKey, SecretKey: st.SecretKey, UseSSL: st.UseSSL, Bucket: cfg.JournalBucket,
	})
	if err != nil {
		return nil, err
	}
	return journal.NewService(journal.Deps{
		Repo:    journalpg.NewRepository(pool),
		Files:   files,
		Symbols: journalSymbols{catalogDirectory{catalog}},
		Prices:  journalPrices{marketredis.NewStockCache(rdb)},
		Chat:    journalChat{chat},
		Guard:   journalGuard,
		Cfg: journal.Settings{
			MaxTrades: cfg.JournalMaxTrades, MaxImageBytes: cfg.JournalMaxImageMB << 20, MaxImagesEach: cfg.JournalMaxImages,
		},
		Log: log,
	}), nil
}
