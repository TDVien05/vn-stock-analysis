package application

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
	"time"
)

type memCatalog struct{ items []market.Instrument }

func (m *memCatalog) SaveCatalog(_ context.Context, items []market.Instrument, _ time.Duration) error {
	m.items = items
	return nil
}

func (m *memCatalog) GetCatalog(context.Context) ([]market.Instrument, error) {
	if m.items == nil {
		return nil, market.ErrNoData
	}
	return m.items, nil
}

type memQueue struct{ reqs map[string]time.Time }

func (q *memQueue) Touch(_ context.Context, s string) error {
	if q.reqs == nil {
		q.reqs = map[string]time.Time{}
	}
	q.reqs[s] = time.Now()
	return nil
}

func (q *memQueue) Requested(context.Context) ([]market.TrackRequest, error) {
	var out []market.TrackRequest
	for s, t := range q.reqs {
		out = append(out, market.TrackRequest{Symbol: s, LastSeen: t})
	}
	return out, nil
}

func (q *memQueue) Forget(_ context.Context, ss ...string) error {
	for _, s := range ss {
		delete(q.reqs, s)
	}
	return nil
}

var sample = []market.Instrument{
	{Symbol: "ACB", MarketID: "STO", SecurityGroupID: "ST", ShortName: "ACB", Name: "Ngân hàng TMCP Á Châu", Indices: []string{"VN30"}},
	{Symbol: "E1VFVN30", MarketID: "STO", SecurityGroupID: "EF", Name: "Quỹ ETF VN30"},
	{Symbol: "FPT", MarketID: "STO", SecurityGroupID: "ST", Name: "Công ty Cổ phần FPT", Indices: []string{"VN30"}},
	{Symbol: "SHB", MarketID: "STX", SecurityGroupID: "ST", Name: "Ngân hàng TMCP Sài Gòn - Hà Nội"},
}

// pagedSource serves a fixed list in pages and ignores the filters except marketID (STO only).
type pagedSource struct {
	fakeStockSource
	items []market.Instrument
	calls int
}

func (p *pagedSource) ListInstruments(_ context.Context, marketID, groupID string, page, limit int) ([]market.Instrument, int, error) {
	p.calls++
	if marketID != "STO" || groupID != "ST" {
		return nil, 0, nil
	}
	start := (page - 1) * limit
	if start >= len(p.items) {
		return nil, len(p.items), nil
	}
	end := min(start+limit, len(p.items))
	return p.items[start:end], len(p.items), nil
}

type fakeSource struct {
	snap    market.IndexSnapshot
	snapErr error
	candles []market.Candle
}

func (f fakeSource) LatestIndex(context.Context, string) (market.IndexSnapshot, error) {
	return f.snap, f.snapErr
}

func (f fakeSource) OHLC(context.Context, string, string, string, time.Time, time.Time) ([]market.Candle, error) {
	return f.candles, nil
}

type memCache struct {
	idx map[string]market.IndexSnapshot
	ser map[string]market.Series
}

func newMemCache() *memCache {
	return &memCache{idx: map[string]market.IndexSnapshot{}, ser: map[string]market.Series{}}
}

func (m *memCache) SaveIndex(_ context.Context, s market.IndexSnapshot, _ time.Duration) error {
	m.idx[s.Name] = s
	return nil
}

func (m *memCache) GetIndex(_ context.Context, n string) (market.IndexSnapshot, error) {
	s, ok := m.idx[n]
	if !ok {
		return s, market.ErrNoData
	}
	return s, nil
}

func (m *memCache) SaveSeries(_ context.Context, s market.Series, _ time.Duration) error {
	m.ser[s.Symbol+s.Resolution] = s
	return nil
}

func (m *memCache) GetSeries(_ context.Context, _, sym, res string) (market.Series, error) {
	s, ok := m.ser[sym+res]
	if !ok {
		return s, market.ErrNoData
	}
	return s, nil
}

// memStocks is an in-memory out.StockCache.
type memStocks struct {
	symbols []string
	views   map[string]*market.StockView
}

func newMemStocks(symbols ...string) *memStocks {
	return &memStocks{symbols: symbols, views: map[string]*market.StockView{}}
}

func (m *memStocks) v(sym string) *market.StockView {
	if m.views[sym] == nil {
		m.views[sym] = &market.StockView{Symbol: sym}
	}
	return m.views[sym]
}

func (m *memStocks) SaveInstrument(_ context.Context, v market.Instrument, _ time.Duration) error {
	m.v(v.Symbol).Instrument = &v
	return nil
}

func (m *memStocks) SaveSecDef(_ context.Context, v market.SecDef, _ time.Duration) error {
	m.v(v.Symbol).SecDef = &v
	return nil
}

func (m *memStocks) SaveStats(_ context.Context, v market.TradeStats, _ time.Duration) error {
	m.v(v.Symbol).Stats = &v
	return nil
}

func (m *memStocks) SaveQuote(_ context.Context, v market.Quote, _ time.Duration) error {
	m.v(v.Symbol).Quote = &v
	return nil
}

func (m *memStocks) SaveForeign(_ context.Context, v market.Foreign, _ time.Duration) error {
	m.v(v.Symbol).Foreign = &v
	return nil
}

func (m *memStocks) ReplaceTrades(_ context.Context, s string, t []market.Trade, _ time.Duration) error {
	m.v(s).Trades = t
	return nil
}

func (m *memStocks) AddTrade(_ context.Context, s string, t market.Trade, max int, _ time.Duration) error {
	v := m.v(s)
	v.Trades = append([]market.Trade{t}, v.Trades...)
	if len(v.Trades) > max {
		v.Trades = v.Trades[:max]
	}
	return nil
}

func (m *memStocks) SaveSymbols(_ context.Context, s []string, _ time.Duration) error {
	m.symbols = s
	return nil
}

func (m *memStocks) GetSymbols(context.Context) ([]string, error) {
	if m.symbols == nil {
		return nil, market.ErrNoData
	}
	return m.symbols, nil
}

func (m *memStocks) GetStock(_ context.Context, s string) (market.StockView, error) {
	v := m.views[s]
	if v == nil || v.Empty() {
		return market.StockView{Symbol: s}, market.ErrNoData
	}
	return *v, nil
}

type fakeStockSource struct {
	stats  market.TradeStats
	quote  market.Quote
	noData bool
	err    error
}

func (f fakeStockSource) Instrument(context.Context, string) (market.Instrument, error) {
	return market.Instrument{Symbol: "HPG", ShortName: "Hoa Phat"}, f.err
}

func (f fakeStockSource) SecDef(context.Context, string) (market.SecDef, error) {
	return market.SecDef{Symbol: "HPG", Reference: 94.1}, nil
}

func (f fakeStockSource) LatestTrades(context.Context, string) ([]market.Trade, market.TradeStats, error) {
	if f.noData {
		return nil, market.TradeStats{}, market.ErrNoData
	}
	return []market.Trade{{Price: f.stats.Price}}, f.stats, nil
}

func (f fakeStockSource) LatestQuote(context.Context, string) (market.Quote, error) {
	return f.quote, nil
}

func (f fakeStockSource) ListInstruments(context.Context, string, string, int, int) ([]market.Instrument, int, error) {
	return nil, 0, nil
}

func (f fakeStockSource) LatestForeign(context.Context, string) (market.Foreign, error) {
	return market.Foreign{}, market.ErrNoData
}

type capturePub struct{ got []market.Event }

func (c *capturePub) Publish(_ context.Context, e market.Event) error {
	c.got = append(c.got, e)
	return nil
}

func day(d int, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, ictZone).UTC() }

// memCompanies is both the store and the cache of company profiles; failWrite makes ReplaceMany fail.
type memCompanies struct {
	byID      map[string]market.Company
	cached    map[string]market.Company
	summary   map[string]market.CompanySummary
	storeGets int
	failWrite bool
	by        string
}

func newMemCompanies() *memCompanies {
	return &memCompanies{byID: map[string]market.Company{}, cached: map[string]market.Company{}}
}

func (m *memCompanies) ReplaceMany(_ context.Context, cs []market.Company, by string, _ time.Time) error {
	if m.failWrite {
		return context.DeadlineExceeded
	}
	for _, c := range cs { // all or nothing: only reached when no failure
		m.byID[c.Symbol] = c
	}
	m.by = by
	return nil
}

func (m *memCompanies) Get(_ context.Context, s string) (market.Company, error) {
	m.storeGets++
	if c, ok := m.byID[s]; ok {
		return c, nil
	}
	return market.Company{}, market.ErrNoData
}

func (m *memCompanies) Summaries(context.Context) (map[string]market.CompanySummary, error) {
	out := map[string]market.CompanySummary{}
	for k, c := range m.byID {
		out[k] = market.CompanySummary{Sector: c.Sector, Shares: c.SharesOutstanding}
	}
	return out, nil
}

func (m *memCompanies) GetSummaries(context.Context) (map[string]market.CompanySummary, error) {
	if m.summary == nil {
		return nil, market.ErrNoData
	}
	return m.summary, nil
}

func (m *memCompanies) SaveSummaries(_ context.Context, s map[string]market.CompanySummary, _ time.Duration) error {
	m.summary = s
	return nil
}

func (m *memCompanies) GetCompany(_ context.Context, s string) (market.Company, error) {
	if c, ok := m.cached[s]; ok {
		return c, nil
	}
	return market.Company{}, market.ErrNoData
}

func (m *memCompanies) SaveCompany(_ context.Context, c market.Company, _ time.Duration) error {
	m.cached[c.Symbol] = c
	return nil
}

func (m *memCompanies) Invalidate(_ context.Context, syms []string) error {
	m.summary = nil
	for _, s := range syms {
		delete(m.cached, s)
	}
	return nil
}
