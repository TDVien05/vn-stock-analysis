package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

const (
	catalogPageSize = 100 // the DNSE spec example; it states no maximum
	catalogMaxPages = 60  // hard stop against a runaway loop
	// Exchanges and security groups listed: HOSE, HNX, UPCOM x stock, ETF.
	catalogMemoryTTL = 5 * time.Minute
	maxSearchResults = 100
	maxPage          = 1_000_000 // keeps page*size far from overflowing
)

var (
	catalogMarkets = []string{"STO", "STX", "UPX"}
	catalogGroups  = []string{"ST", "EF"}
)

// CatalogSyncer downloads the listing from the provider (worker only).
type CatalogSyncer struct {
	src   out.StockSource
	cache out.CatalogCache
	ttl   time.Duration
}

// NewCatalogSyncer builds the worker-side catalog service.
func NewCatalogSyncer(src out.StockSource, cache out.CatalogCache, ttl time.Duration) *CatalogSyncer {
	return &CatalogSyncer{src: src, cache: cache, ttl: ttl}
}

// Sync pages through every exchange x group and stores the merged, sorted listing. A failing
// segment aborts the run so a partial listing never replaces a complete one.
func (s *CatalogSyncer) Sync(ctx context.Context) (int, error) {
	all := map[string]market.Instrument{}
	for _, m := range catalogMarkets {
		for _, g := range catalogGroups {
			seen := 0
			for page := 1; page <= catalogMaxPages; page++ {
				items, total, err := s.src.ListInstruments(ctx, m, g, page, catalogPageSize)
				if err != nil {
					return 0, fmt.Errorf("list %s/%s page %d: %w", m, g, page, err)
				}
				fresh := 0
				for _, it := range items {
					if !market.ValidSymbol(it.Symbol) {
						continue
					}
					if _, dup := all[it.Symbol]; !dup {
						fresh++
					}
					all[it.Symbol] = it
				}
				seen += len(items)
				if len(items) == 0 || fresh == 0 || (total > 0 && seen >= total) {
					break
				}
			}
		}
	}
	if len(all) == 0 {
		return 0, errors.New("catalog: provider returned no instruments")
	}
	list := make([]market.Instrument, 0, len(all))
	for _, v := range all {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Symbol < list[j].Symbol })
	if err := s.cache.SaveCatalog(ctx, list, s.ttl); err != nil {
		return 0, err
	}
	return len(list), nil
}

// HasCatalog reports whether a listing is already cached.
func (s *CatalogSyncer) HasCatalog(ctx context.Context) bool {
	_, err := s.cache.GetCatalog(ctx)
	return err == nil
}

// CatalogService implements in.CatalogQuery over the cached listing (API side, never calls the provider).
type CatalogService struct {
	cache out.CatalogCache
	now   func() time.Time

	mu       sync.Mutex
	items    []market.Instrument
	index    map[string]string // symbol -> folded searchable text
	loadedAt time.Time
}

var _ in.CatalogQuery = (*CatalogService)(nil)

// NewCatalogService builds the read-side catalog.
func NewCatalogService(cache out.CatalogCache) *CatalogService {
	return &CatalogService{cache: cache, now: time.Now}
}

func (c *CatalogService) load(ctx context.Context) ([]market.Instrument, map[string]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items != nil && c.now().Sub(c.loadedAt) < catalogMemoryTTL {
		return c.items, c.index, nil
	}
	items, err := c.cache.GetCatalog(ctx)
	if err != nil {
		return nil, nil, err
	}
	idx := make(map[string]string, len(items))
	for _, it := range items {
		idx[it.Symbol] = Fold(it.ShortName + " " + it.Name)
	}
	c.items, c.index, c.loadedAt = items, idx, c.now()
	return items, idx, nil
}

// Lookup returns one listed instrument, or market.ErrNoData if it is not listed (or no catalog yet).
func (c *CatalogService) Lookup(ctx context.Context, symbol string) (market.Instrument, error) {
	items, _, err := c.load(ctx)
	if err != nil {
		return market.Instrument{}, err
	}
	i, ok := slices.BinarySearchFunc(items, symbol, func(it market.Instrument, s string) int { return strings.Compare(it.Symbol, s) })
	if !ok {
		return market.Instrument{}, market.ErrNoData
	}
	return items[i], nil
}

// Search filters and ranks the listing: exact symbol, symbol prefix, symbol contains, then name matches.
func (c *CatalogService) Search(ctx context.Context, f market.CatalogFilter) (market.CatalogPage, error) {
	items, idx, err := c.load(ctx)
	if err != nil {
		return market.CatalogPage{}, err
	}
	if f.PageSize <= 0 || f.PageSize > maxSearchResults {
		f.PageSize = 50
	}
	f.Page = min(max(f.Page, 1), maxPage)
	q := Fold(strings.TrimSpace(f.Query))

	type hit struct {
		it   market.Instrument
		rank int
	}
	var hits []hit
	for _, it := range items {
		if rank, ok := matchCatalog(it, idx[it.Symbol], f, q); ok {
			hits = append(hits, hit{it, rank})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].rank < hits[j].rank }) // items are already symbol-sorted

	page := market.CatalogPage{Total: len(hits), Page: f.Page, PageSize: f.PageSize, Items: []market.Instrument{}}
	start := (f.Page - 1) * f.PageSize
	for i := start; i < len(hits) && i < start+f.PageSize; i++ {
		page.Items = append(page.Items, hits[i].it)
	}
	return page, nil
}

var vnFold = func() map[rune]rune {
	m := map[rune]rune{'đ': 'd', 'Đ': 'd'}
	for base, set := range map[rune]string{
		'a': "àáạảãâầấậẩẫăằắặẳẵ", 'e': "èéẹẻẽêềếệểễ", 'i': "ìíịỉĩ", 'o': "òóọỏõôồốộổỗơờớợởỡ",
		'u': "ùúụủũưừứựửữ", 'y': "ỳýỵỷỹ",
	} {
		for _, r := range set {
			m[r] = base
			m[[]rune(strings.ToUpper(string(r)))[0]] = base
		}
	}
	return m
}()

// Fold lowercases and strips Vietnamese diacritics so "ngan hang" matches "Ngân hàng".
func Fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if f, ok := vnFold[r]; ok {
			r = f
		}
		b.WriteRune(r)
	}
	return b.String()
}

// matchCatalog applies the facet filters and the folded query q. rank 0 is the best match: exact symbol,
// symbol prefix, symbol contains, then name matches (text is the folded searchable name of it).
func matchCatalog(it market.Instrument, text string, f market.CatalogFilter, q string) (rank int, ok bool) {
	if f.MarketID != "" && it.MarketID != f.MarketID || f.GroupID != "" && it.SecurityGroupID != f.GroupID ||
		f.Index != "" && !slices.Contains(it.Indices, f.Index) {
		return 0, false
	}
	if q == "" {
		return 0, true
	}
	sym := strings.ToLower(it.Symbol)
	switch {
	case sym == q:
		return 0, true
	case strings.HasPrefix(sym, q):
		return 1, true
	case strings.Contains(sym, q):
		return 2, true
	case strings.Contains(text, q):
		return 3, true
	}
	return 0, false
}
