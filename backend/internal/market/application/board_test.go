package application

import (
	"context"
	"reflect"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeTracked struct{ views []market.StockView }

func (f fakeTracked) Tracked(context.Context) ([]market.StockView, error) { return f.views, nil }
func (f fakeTracked) Stock(context.Context, string) (market.StockView, error) {
	return market.StockView{}, market.ErrNotTracked
}

type fakeStreaming struct{ syms []string }

func (f fakeStreaming) Streaming(context.Context) ([]string, error) { return f.syms, nil }

func f64(v float64) *float64 { return &v }

// boardFixture: FPT tracked and streaming (price 103, +3%), HPG from the sweep (+1%), VCB swept with a
// bigger value, SHB swept with no bars, ACB never swept.
func boardFixture() *BoardService {
	items := []market.Instrument{
		{Symbol: "ACB", MarketID: "STO", SecurityGroupID: "ST", ShortName: "ACB", Name: "Ngân hàng Á Châu", Indices: []string{"VN30"}},
		{Symbol: "FPT", MarketID: "STO", SecurityGroupID: "ST", ShortName: "FPT", Name: "Công ty FPT", Indices: []string{"VN30"}},
		{Symbol: "HPG", MarketID: "STO", SecurityGroupID: "ST", ShortName: "Hòa Phát", Name: "Tập đoàn Hòa Phát"},
		{Symbol: "SHB", MarketID: "STX", SecurityGroupID: "ST", ShortName: "SHB", Name: "Ngân hàng Sài Gòn - Hà Nội"},
		{Symbol: "VCB", MarketID: "STO", SecurityGroupID: "ST", ShortName: "Vietcombank", Name: "Ngân hàng Ngoại thương", Indices: []string{"VN30"}},
	}
	eods := newMemEOD()
	eods.m["FPT"] = market.EOD{Symbol: "FPT", Day: "2026-12-16", Close: 99, PrevClose: 98, Volume: 1, AvgValue20: 2e9}
	eods.m["HPG"] = market.EOD{Symbol: "HPG", Day: "2026-12-17", Close: 25.25, PrevClose: 25, Volume: 7000, AvgValue20: 9e9}
	eods.m["VCB"] = market.EOD{Symbol: "VCB", Day: "2026-12-17", Close: 90, PrevClose: 100, Volume: 300, AvgValue20: 5e10}
	eods.m["SHB"] = market.EOD{Symbol: "SHB", ScannedFor: "2026-12-17"}
	views := []market.StockView{{Symbol: "FPT",
		SecDef: &market.SecDef{Reference: 100, Ceiling: 107, Floor: 93, Time: time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC)},
		Stats:  &market.TradeStats{Price: 103, TotalVolume: 5000, Time: time.Date(2026, 12, 17, 4, 0, 0, 0, time.UTC)}}}
	return NewBoardService(NewCatalogService(&memCatalog{items: items}), eods, fakeTracked{views}, fakeStreaming{[]string{"FPT"}})
}

func symbols(p market.BoardPage) []string {
	out := []string{}
	for _, r := range p.Items {
		out = append(out, r.Symbol)
	}
	return out
}

func TestBoardJoinAndSort(t *testing.T) {
	b, ctx := boardFixture(), context.Background()
	p, err := b.Board(ctx, market.BoardFilter{})
	if err != nil || p.Total != 5 || p.Listed != 5 || p.WithData != 3 {
		t.Fatalf("%+v %v", p, err)
	}
	if got := symbols(p); !reflect.DeepEqual(got, []string{"ACB", "FPT", "HPG", "SHB", "VCB"}) {
		t.Fatalf("default order %v", got)
	}
	fpt, acb, shb := p.Items[1], p.Items[0], p.Items[3]
	if !fpt.Live || *fpt.Price != 103 || *fpt.ChangePct != 3 || *fpt.Ceiling != 107 || *fpt.Volume != 5000 || *fpt.AvgValue20 != 2e9 {
		t.Fatalf("live row %+v", fpt)
	}
	if acb.Price != nil || acb.Volume != nil || acb.Day != "" || acb.Indices[0] != "VN30" {
		t.Fatalf("unswept row %+v", acb)
	}
	if shb.Price != nil || shb.Volume != nil {
		t.Fatalf("no-bar row %+v", shb)
	}
	if hpg := p.Items[2]; hpg.Live || *hpg.Price != 25.25 || hpg.Ceiling != nil || hpg.Name != "Hòa Phát" {
		t.Fatalf("eod row %+v", hpg)
	}

	for _, c := range []struct {
		name string
		f    market.BoardFilter
		want []string
	}{
		{"price asc, unknown last", market.BoardFilter{Sort: "price"}, []string{"HPG", "VCB", "FPT", "ACB", "SHB"}},
		{"price desc, unknown last", market.BoardFilter{Sort: "price", Desc: true}, []string{"FPT", "VCB", "HPG", "ACB", "SHB"}},
		{"change desc", market.BoardFilter{Sort: "change", Desc: true}, []string{"FPT", "HPG", "VCB", "ACB", "SHB"}},
		{"change asc", market.BoardFilter{Sort: "change"}, []string{"VCB", "HPG", "FPT", "ACB", "SHB"}},
		{"volume desc", market.BoardFilter{Sort: "volume", Desc: true}, []string{"HPG", "FPT", "VCB", "ACB", "SHB"}},
		{"value desc", market.BoardFilter{Sort: "value", Desc: true}, []string{"VCB", "HPG", "FPT", "ACB", "SHB"}},
		{"symbol desc", market.BoardFilter{Sort: "symbol", Desc: true}, []string{"VCB", "SHB", "HPG", "FPT", "ACB"}},
	} {
		p, _ := b.Board(ctx, c.f)
		if got := symbols(p); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestBoardFilters(t *testing.T) {
	b, ctx := boardFixture(), context.Background()
	for _, c := range []struct {
		name string
		f    market.BoardFilter
		want []string
	}{
		{"market", market.BoardFilter{CatalogFilter: market.CatalogFilter{MarketID: "STX"}}, []string{"SHB"}},
		{"index", market.BoardFilter{CatalogFilter: market.CatalogFilter{Index: "VN30"}}, []string{"ACB", "FPT", "VCB"}},
		{"min price drops unknown", market.BoardFilter{MinPrice: f64(50)}, []string{"FPT", "VCB"}},
		{"max price drops unknown", market.BoardFilter{MaxPrice: f64(50)}, []string{"HPG"}},
		{"price range", market.BoardFilter{MinPrice: f64(25.25), MaxPrice: f64(90)}, []string{"HPG", "VCB"}},
		{"change range with negatives", market.BoardFilter{MinChange: f64(-20), MaxChange: f64(1)}, []string{"HPG", "VCB"}},
		{"min change", market.BoardFilter{MinChange: f64(2)}, []string{"FPT"}},
		{"min volume", market.BoardFilter{MinVolume: f64(5000)}, []string{"FPT", "HPG"}},
		{"min value", market.BoardFilter{MinValue: f64(5e9)}, []string{"HPG", "VCB"}},
		{"combined", market.BoardFilter{MinValue: f64(5e9), MinChange: f64(0)}, []string{"HPG"}},
		{"nothing", market.BoardFilter{MinPrice: f64(1000)}, []string{}},
	} {
		p, err := b.Board(ctx, c.f)
		if err != nil || !reflect.DeepEqual(symbols(p), c.want) || p.Total != len(c.want) {
			t.Errorf("%s: %v %d %v", c.name, symbols(p), p.Total, err)
		}
	}

	// A query keeps the rank order unless a sort is given.
	q := market.BoardFilter{CatalogFilter: market.CatalogFilter{Query: "ngan hang"}}
	if p, _ := b.Board(ctx, q); !reflect.DeepEqual(symbols(p), []string{"ACB", "SHB", "VCB"}) {
		t.Errorf("name query %v", symbols(p))
	}
	q = market.BoardFilter{CatalogFilter: market.CatalogFilter{Query: "h"}} // HPG, SHB prefix/contains before name hits
	if p, _ := b.Board(ctx, q); symbols(p)[0] != "HPG" {
		t.Errorf("rank order %v", symbols(p))
	}
	q.Sort, q.Desc = "symbol", true
	if p, _ := b.Board(ctx, q); symbols(p)[0] != "VCB" {
		t.Errorf("explicit sort %v", symbols(p))
	}
}

func TestBoardPaging(t *testing.T) {
	b, ctx := boardFixture(), context.Background()
	p, _ := b.Board(ctx, market.BoardFilter{CatalogFilter: market.CatalogFilter{Page: 2, PageSize: 2}})
	if !reflect.DeepEqual(symbols(p), []string{"HPG", "SHB"}) || p.Total != 5 || p.Page != 2 || p.PageSize != 2 {
		t.Fatalf("%+v", p)
	}
	if p, _ = b.Board(ctx, market.BoardFilter{CatalogFilter: market.CatalogFilter{Page: 9, PageSize: 2}}); len(p.Items) != 0 || p.Items == nil || p.Total != 5 {
		t.Fatalf("past the end %+v", p)
	}
	if p, _ = b.Board(ctx, market.BoardFilter{CatalogFilter: market.CatalogFilter{PageSize: 1000}}); p.PageSize != 100 {
		t.Fatalf("page size %d", p.PageSize)
	}
	if p, _ = b.Board(ctx, market.BoardFilter{}); p.Page != 1 || p.PageSize != 50 {
		t.Fatalf("defaults %+v", p)
	}
}

func TestBoardCachesAndNeedsCatalog(t *testing.T) {
	b, ctx := boardFixture(), context.Background()
	now := time.Now()
	b.now = func() time.Time { return now }
	p, _ := b.Board(ctx, market.BoardFilter{})
	b.eods.(*memEOD).m["ACB"] = market.EOD{Symbol: "ACB", Day: "2026-12-17", Close: 30, PrevClose: 30}
	if p2, _ := b.Board(ctx, market.BoardFilter{}); p2.WithData != p.WithData {
		t.Fatal("rows rebuilt within the memory window")
	}
	now = now.Add(6 * time.Second)
	if p2, _ := b.Board(ctx, market.BoardFilter{}); p2.WithData != p.WithData+1 {
		t.Fatal("rows not rebuilt after the window")
	}

	empty := NewBoardService(NewCatalogService(&memCatalog{}), newMemEOD(), fakeTracked{}, nil)
	if _, err := empty.Board(ctx, market.BoardFilter{}); err != market.ErrNoData {
		t.Fatalf("no catalog: %v", err)
	}
}
