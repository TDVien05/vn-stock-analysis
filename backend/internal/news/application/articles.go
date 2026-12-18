// Package application holds the news use cases: find recent articles about a symbol with a web search,
// and have the chat model summarize the top ones. Every outside call is behind a cache, so opening a
// symbol many times costs one search per CacheTTL.
package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/in"
	"stock-analysis/backend/internal/news/port/out"
)

// Settings are the limits of the feature, from env (NEWS_*).
type Settings struct {
	Domains     []string      // sites searched, empty for any
	Dedicated   []string      // sites that get a search of their own (DNSE), so they are not crowded out
	Lookback    time.Duration // how far back articles may be
	MaxResults  int           // articles listed
	FetchCount  int           // articles read for the summary
	CacheTTL    time.Duration // how long a digest and a summary are reused
	ContentCap  int           // characters of one article handed to the model
	ContentKeep time.Duration // how long a stored page text is reused before reading it again
}

// Deps is what the service needs.
type Deps struct {
	Search  out.Searcher
	Fetch   out.Fetcher
	Chat    out.Chat
	Guard   out.AdviceGuard
	Symbols out.SymbolDirectory
	Store   out.Store
	Cache   out.Cache
	Cfg     Settings
	Log     *slog.Logger
	Now     func() time.Time
}

// Service implements in.News.
type Service struct {
	Deps
	// flight makes users who open the same cold symbol at once share one search and one summary.
	flight singleflight.Group
}

var _ in.News = (*Service)(nil)

// NewService returns the news service.
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Cfg.MaxResults <= 0 {
		d.Cfg.MaxResults = 10
	}
	if d.Cfg.FetchCount <= 0 {
		d.Cfg.FetchCount = 5
	}
	if d.Cfg.CacheTTL <= 0 {
		d.Cfg.CacheTTL = time.Hour
	}
	if d.Cfg.ContentCap <= 0 {
		d.Cfg.ContentCap = 4000
	}
	if d.Cfg.ContentKeep <= 0 {
		d.Cfg.ContentKeep = 24 * time.Hour
	}
	return &Service{Deps: d}
}

// How long a shared search or summary may run, whoever is still waiting for it.
const (
	searchBudget  = 50 * time.Second
	summaryBudget = 160 * time.Second
)

func articlesKey(sym string) string { return "news:articles:" + sym }

// Articles returns the cached digest, or searches once and caches it.
func (s *Service) Articles(ctx context.Context, symbol string) (domain.Digest, error) {
	sym, err := domain.NormalizeSymbol(symbol)
	if err != nil {
		return domain.Digest{}, err
	}
	if d, ok := s.cachedDigest(ctx, sym); ok {
		return d, nil
	}
	if !s.Search.Configured() {
		return domain.Digest{}, domain.ErrNotConfigured
	}
	v, err, _ := s.flight.Do("articles:"+sym, func() (any, error) {
		// The search is shared by everyone waiting on this symbol, so it must not stop when the first
		// caller goes away.
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), searchBudget)
		defer cancel()
		// Another caller may have filled the cache while this one waited.
		if d, ok := s.cachedDigest(fctx, sym); ok {
			return d, nil
		}
		return s.search(fctx, sym)
	})
	if err != nil {
		return domain.Digest{}, err
	}
	return v.(domain.Digest), nil
}

func (s *Service) cachedDigest(ctx context.Context, sym string) (domain.Digest, bool) {
	b, ok, err := s.Cache.Get(ctx, articlesKey(sym))
	if err != nil {
		s.Log.Warn("read cached news failed", "symbol", sym, "err", err)
		return domain.Digest{}, false
	}
	if !ok {
		return domain.Digest{}, false
	}
	var d domain.Digest
	if json.Unmarshal(b, &d) != nil {
		return domain.Digest{}, false
	}
	return d, true
}

// search asks the listing for the company name (so a junk symbol spends no quota), then runs one
// search for the symbol and that name.
func (s *Service) search(ctx context.Context, sym string) (domain.Digest, error) {
	name, err := s.Symbols.Name(ctx, sym)
	if err != nil {
		return domain.Digest{}, err
	}
	q := sym
	if name = strings.TrimSpace(name); name != "" {
		q = sym + " " + name
	}
	minutes := int(s.Cfg.Lookback / time.Minute)
	if minutes < 1 {
		minutes = 30 * 24 * 60
	}
	query := func(domains []string) out.SearchQuery {
		return out.SearchQuery{
			Query:          q,
			Purpose:        "Recent financial news that may move the stock of the Vietnamese listed company " + sym + ": results, dividends, capital, owners, management, contracts",
			Domains:        domains,
			RecencyMinutes: minutes,
			Location:       "VN",
			Language:       "vi",
		}
	}
	// The main search and the dedicated one run together; the dedicated one only adds, so its failure
	// is logged and the main result is used alone.
	var (
		extra    []domain.Article
		extraErr error
		wg       sync.WaitGroup
	)
	if len(s.Cfg.Dedicated) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			extra, extraErr = s.Search.Search(ctx, query(s.Cfg.Dedicated))
		}()
	}
	hits, err := s.Search.Search(ctx, query(s.Cfg.Domains))
	wg.Wait()
	if extraErr != nil {
		s.Log.Warn("dedicated news search failed", "symbol", sym, "err", extraErr)
	}
	if err != nil {
		if errors.Is(err, domain.ErrNotConfigured) || errors.Is(err, domain.ErrQuota) ||
			errors.Is(err, domain.ErrBusy) || errors.Is(err, domain.ErrSourceFailed) {
			return domain.Digest{}, err
		}
		return domain.Digest{}, fmt.Errorf("%w: %v", domain.ErrSourceFailed, err)
	}
	all := append(hits, extra...)
	ranked := domain.Rank(domain.Tidy(all, 0), sym, name, s.Cfg.MaxResults)
	d := domain.Digest{Symbol: sym, Articles: ranked, FetchedAt: s.Now().UTC()}
	s.Log.Info("news searched", "symbol", sym, "hits", len(hits), "dedicated_hits", len(extra), "kept", len(d.Articles))

	if len(d.Articles) > 0 {
		if err := s.Store.SaveArticles(ctx, sym, d.Articles); err != nil {
			s.Log.Warn("store news failed", "symbol", sym, "err", err)
		}
	}
	// An empty list is cached too: searching again within the TTL would find the same nothing.
	if b, err := json.Marshal(d); err == nil {
		if err := s.Cache.Set(ctx, articlesKey(sym), b, s.Cfg.CacheTTL); err != nil {
			s.Log.Warn("cache news failed", "symbol", sym, "err", err)
		}
	}
	return d, nil
}
