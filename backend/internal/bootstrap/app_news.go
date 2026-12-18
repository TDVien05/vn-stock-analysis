package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	insightdomain "stock-analysis/backend/internal/insight/domain"
	marketapp "stock-analysis/backend/internal/market/application"
	marketdomain "stock-analysis/backend/internal/market/domain"
	newspg "stock-analysis/backend/internal/news/adapter/out/postgres"
	newsredis "stock-analysis/backend/internal/news/adapter/out/redis"
	"stock-analysis/backend/internal/news/adapter/out/tinyfish"
	news "stock-analysis/backend/internal/news/application"
	newsdomain "stock-analysis/backend/internal/news/domain"
	newsout "stock-analysis/backend/internal/news/port/out"
	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/openrouter"
	platformredis "stock-analysis/backend/internal/platform/redis"
)

// newsSymbols gives the news feature the company name of a listed symbol, so the search is for
// "HPG Tập đoàn Hòa Phát" and a symbol that is not listed spends no search quota.
type newsSymbols struct{ c *marketapp.CatalogService }

// legalForm is the legal prefix of a Vietnamese company name; news rarely writes it.
var legalForm = regexp.MustCompile(`(?i)^\s*(tổng\s+)?(công\s+ty|ctcp)\s+(cổ\s+phần|tnhh)?\s*`)

func (d newsSymbols) Name(ctx context.Context, symbol string) (string, error) {
	inst, err := d.c.Lookup(ctx, symbol)
	switch {
	case err == nil:
		return strings.TrimSpace(legalForm.ReplaceAllString(inst.Name, "")), nil
	case errors.Is(err, marketdomain.ErrNoData):
		if _, serr := d.c.Search(ctx, marketdomain.CatalogFilter{PageSize: 1}); serr != nil {
			return "", newsdomain.ErrCatalogDown
		}
		return "", newsdomain.ErrUnknownSymbol
	default:
		return "", err
	}
}

// newsChat adapts the shared OpenRouter chat client and translates its errors.
type newsChat struct{ c *openrouter.Client }

func (a newsChat) Configured() bool { return a.c.Configured() }

func (a newsChat) Complete(ctx context.Context, system, user string) (newsout.Reply, error) {
	r, err := a.c.Complete(ctx, system, user)
	if err != nil {
		if errors.Is(err, openrouter.ErrNotConfigured) {
			return newsout.Reply{}, newsdomain.ErrLLMNotConfigured
		}
		return newsout.Reply{}, fmt.Errorf("%w: %v", newsdomain.ErrLLMFailed, err)
	}
	return newsout.Reply{
		Text: r.Text, Model: r.Model, PromptTokens: r.PromptTokens,
		CompletionTokens: r.CompletionTokens, CostUSD: r.CostUSD,
	}, nil
}

// citation is a news summary's source marker, "[3]". Its digit would complete the price rules of the
// shared guard ("giá bán thép tăng [2]" reads like "giá bán ... 2"), so it is removed before the check.
var citation = regexp.MustCompile(`\[\d+\]`)

// newsGuard is the insight feature's advice guard (one set of rules for every AI text), minus citations.
func newsGuard(text string) int {
	return insightdomain.ContainsAdvice(citation.ReplaceAllString(text, ""))
}

func newNews(pool *pgxpool.Pool, rdb *goredis.Client, cfg config.Config, chat *openrouter.Client, catalog *marketapp.CatalogService, log *slog.Logger) (*news.Service, error) {
	n := cfg.News
	tf, err := tinyfish.New(tinyfish.Config{
		APIKey: n.TinyFishAPIKey, SearchURL: n.TinyFishSearchURL, FetchURL: n.TinyFishFetchURL,
		Timeout: n.TinyFishTimeout, MaxRetries: n.TinyFishRetries,
		SearchPerMinute: n.TinyFishSearchPerMin, FetchPerMinute: n.TinyFishFetchPerMin,
	}, platformredis.NewRateLimiter(rdb), log)
	if err != nil {
		return nil, err
	}
	if !tf.Configured() {
		log.Info("news search disabled: TINYFISH_API_KEY is not set")
	}
	return news.NewService(news.Deps{
		Search:  tf,
		Fetch:   tf,
		Chat:    newsChat{chat},
		Guard:   newsGuard,
		Symbols: newsSymbols{catalog},
		Store:   newspg.NewStore(pool),
		Cache:   newsredis.NewCache(rdb),
		Cfg: news.Settings{
			Domains: n.NewsDomains, Dedicated: n.NewsDedicatedDomains, Lookback: n.NewsLookback, MaxResults: n.NewsMaxResults,
			FetchCount: n.NewsFetchCount, CacheTTL: n.NewsCacheTTL,
		},
		Log: log,
	}), nil
}

// cleanNews applies the news retention rules now and then daily, until ctx is cancelled. It logs
// counts only. Running it in several API instances is harmless.
func cleanNews(ctx context.Context, pool *pgxpool.Pool, cfg config.News, log *slog.Logger) {
	c := news.Cleaner{Store: newspg.NewStore(pool), Keep: news.Retention{
		Content: cfg.NewsContentRetention, Articles: cfg.NewsArticleRetention, Summaries: cfg.NewsSummaryRetention,
	}}
	daily := time.NewTicker(24 * time.Hour)
	defer daily.Stop()
	for {
		r, err := c.Clean(ctx)
		if err != nil {
			log.Warn("news cleanup failed", "err", err)
		}
		log.Info("news cleanup done", "contents_cleared", r.Contents, "articles_deleted", r.Articles, "summaries_deleted", r.Summaries)
		select {
		case <-ctx.Done():
			return
		case <-daily.C:
		}
	}
}
