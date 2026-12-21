package application

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

const boardMemoryTTL = 5 * time.Second

// BoardService implements in.BoardQuery. It joins the listing, the end-of-day sweep and the live cache
// of tracked symbols, keeps the joined rows in memory for a few seconds (the endpoint is public, so
// requests must not each read Redis), and filters, sorts and pages them per request.
type BoardService struct {
	catalog   *CatalogService
	eods      out.EODStore
	stocks    in.StockQuery
	streaming in.StreamingQuery
	companies in.CompanyQuery // optional
	now       func() time.Time

	mu       sync.Mutex // also makes concurrent callers share one rebuild
	rows     []boardEntry
	withData int
	builtAt  time.Time
}

var _ in.BoardQuery = (*BoardService)(nil)

type boardEntry struct {
	inst market.Instrument
	text string // folded searchable name
	row  market.BoardRow
}

// WithCompanies adds sector and market cap to the rows. A failing read leaves them unknown.
func (b *BoardService) WithCompanies(q in.CompanyQuery) *BoardService {
	b.companies = q
	return b
}

// NewBoardService builds the read-side board. streaming may be nil.
func NewBoardService(c *CatalogService, eods out.EODStore, stocks in.StockQuery, streaming in.StreamingQuery) *BoardService {
	return &BoardService{catalog: c, eods: eods, stocks: stocks, streaming: streaming, now: time.Now}
}

func (b *BoardService) build(ctx context.Context) ([]boardEntry, int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.rows != nil && b.now().Sub(b.builtAt) < boardMemoryTTL {
		return b.rows, b.withData, nil
	}
	items, idx, err := b.catalog.load(ctx)
	if err != nil {
		return nil, 0, err
	}
	eods, err := b.eods.GetEODs(ctx)
	if err != nil {
		return nil, 0, err
	}
	views, err := b.stocks.Tracked(ctx)
	if err != nil {
		return nil, 0, err
	}
	live := map[string]bool{}
	if b.streaming != nil {
		syms, _ := b.streaming.Streaming(ctx) // best effort: without it nothing is flagged live
		for _, s := range syms {
			live[s] = true
		}
	}
	byView := make(map[string]*market.StockView, len(views))
	for i := range views {
		byView[views[i].Symbol] = &views[i]
	}
	var profiles map[string]market.CompanySummary
	if b.companies != nil {
		profiles, _ = b.companies.Summaries(ctx) // best effort: without it sector and cap stay unknown
	}
	rows := make([]boardEntry, len(items))
	withData := 0
	for i, it := range items {
		var e *market.EOD
		if v, ok := eods[it.Symbol]; ok {
			e = &v
		}
		r := market.NewBoardRow(it, byView[it.Symbol], e, live[it.Symbol])
		if p, ok := profiles[it.Symbol]; ok {
			r.Sector, r.MarketCap = p.Sector, market.MarketCap(p.Shares, r.Price)
		}
		if r.Price != nil {
			withData++
		}
		rows[i] = boardEntry{inst: it, text: idx[it.Symbol], row: r}
	}
	b.rows, b.withData, b.builtAt = rows, withData, b.now()
	return rows, withData, nil
}

func within(v *float64, lo, hi *float64) bool {
	if lo == nil && hi == nil {
		return true
	}
	return v != nil && (lo == nil || *v >= *lo) && (hi == nil || *v <= *hi)
}

// sortKey is the value a sort orders by; ok=false means unknown.
func sortKey(r market.BoardRow, sort string) (float64, bool) {
	var p *float64
	switch sort {
	case market.SortPrice:
		p = r.Price
	case market.SortChange:
		p = r.ChangePct
	case market.SortValue:
		p = r.AvgValue20
	case market.SortCap:
		p = r.MarketCap
	case market.SortVolume:
		if r.Volume != nil {
			return float64(*r.Volume), true
		}
	}
	if p == nil {
		return 0, false
	}
	return *p, true
}

// Board filters, sorts and pages the joined rows.
func (b *BoardService) Board(ctx context.Context, f market.BoardFilter) (market.BoardPage, error) {
	entries, withData, err := b.build(ctx)
	if err != nil {
		return market.BoardPage{}, err
	}
	if f.PageSize <= 0 {
		f.PageSize = 50
	}
	f.PageSize = min(f.PageSize, maxSearchResults)
	f.Page = min(max(f.Page, 1), maxPage)
	q := Fold(strings.TrimSpace(f.Query))
	sector := strings.TrimSpace(f.Sector)

	type hit struct {
		row  market.BoardRow
		rank int
	}
	var hits []hit
	for _, e := range entries {
		rank, ok := matchCatalog(e.inst, e.text, f.CatalogFilter, q)
		r := e.row
		var vol *float64
		if r.Volume != nil {
			v := float64(*r.Volume)
			vol = &v
		}
		if !ok || !within(r.Price, f.MinPrice, f.MaxPrice) || !within(r.ChangePct, f.MinChange, f.MaxChange) ||
			!within(vol, f.MinVolume, nil) || !within(r.AvgValue20, f.MinValue, nil) ||
			!within(r.MarketCap, f.MinCap, f.MaxCap) || sector != "" && (r.Sector == nil || *r.Sector != sector) {
			continue
		}
		hits = append(hits, hit{r, rank})
	}
	sortBy := f.Sort
	if sortBy == "" && q == "" {
		sortBy = market.SortSymbol
	}
	slices.SortStableFunc(hits, func(a, b hit) int { // the rows are already symbol-sorted
		if sortBy == "" {
			return cmp.Compare(a.rank, b.rank)
		}
		if sortBy == market.SortSymbol {
			if f.Desc {
				return strings.Compare(b.row.Symbol, a.row.Symbol)
			}
			return strings.Compare(a.row.Symbol, b.row.Symbol)
		}
		ka, oka := sortKey(a.row, sortBy)
		kb, okb := sortKey(b.row, sortBy)
		switch {
		case oka != okb: // unknown last, both directions
			if oka {
				return -1
			}
			return 1
		case !oka:
			return 0
		case f.Desc:
			return cmp.Compare(kb, ka)
		}
		return cmp.Compare(ka, kb)
	})

	page := market.BoardPage{Total: len(hits), Page: f.Page, PageSize: f.PageSize, WithData: withData, Listed: len(entries),
		Items: []market.BoardRow{}}
	for i := (f.Page - 1) * f.PageSize; i < len(hits) && i < f.Page*f.PageSize; i++ {
		page.Items = append(page.Items, hits[i].row)
	}
	return page, nil
}
