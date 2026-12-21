package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	market "stock-analysis/backend/internal/market/domain"
)

const companyHeader = "symbol,sector,shares_outstanding,leaders,shareholders\n"

func importer(m *memCompanies, listed ...string) *CompanyImporter {
	var items []market.Instrument
	for _, s := range listed {
		items = append(items, market.Instrument{Symbol: s})
	}
	return NewCompanyImporter(m, m, NewCatalogService(&memCatalog{items: items}), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestCompanyImportWritesReplacesAndInvalidates(t *testing.T) {
	m, ctx := newMemCompanies(), context.Background()
	imp := importer(m, "ZZZ1", "ZZZ2", "ZZZ3")
	m.byID["ZZZ3"] = market.Company{Symbol: "ZZZ3"} // not in the file: untouched
	m.summary = map[string]market.CompanySummary{}
	m.cached["ZZZ1"] = market.Company{Symbol: "ZZZ1"}

	res, err := imp.Import(ctx, "user-1", []byte(companyHeader+"ZZZ1,Sector A,1000,,\nZZZ2,,,N - P,\n"), false)
	if err != nil || res.Rows != 2 || m.by != "user-1" {
		t.Fatalf("%+v %v", res, err)
	}
	if *m.byID["ZZZ1"].Sector != "Sector A" || len(m.byID["ZZZ2"].Leaders) != 1 || m.byID["ZZZ3"].Symbol != "ZZZ3" {
		t.Fatalf("%+v", m.byID)
	}
	if m.summary != nil || len(m.cached) != 0 {
		t.Fatal("the summary and the touched symbols must leave the cache")
	}

	// A second import replaces the whole row: an empty cell clears the field.
	if _, err := imp.Import(ctx, "user-1", []byte(companyHeader+"ZZZ1,,,N - P,\n"), false); err != nil {
		t.Fatal(err)
	}
	if c := m.byID["ZZZ1"]; c.Sector != nil || c.SharesOutstanding != nil || len(c.Leaders) != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestCompanyImportIsAllOrNothing(t *testing.T) {
	m, ctx := newMemCompanies(), context.Background()
	imp := importer(m, "ZZZ1")
	_, err := imp.Import(ctx, "u", []byte(companyHeader+"ZZZ1,A,,,\nQQQ9,B,,,\nZZZ1,C,,,\nZZZ1,,x,,\n"), false)
	var inv *market.CompanyImportInvalid
	if !errors.As(err, &inv) || inv.Count != 3 || len(m.byID) != 0 {
		t.Fatalf("%v %+v", err, m.byID)
	}
	got := []string{}
	for _, r := range inv.Rows {
		got = append(got, r.Code)
	}
	if strings.Join(got, ",") != "unknown_symbol,duplicate_symbol,invalid_shares" {
		t.Fatalf("%v (rows in file order)", got)
	}
	m.failWrite = true
	if _, err := imp.Import(ctx, "u", []byte(companyHeader+"ZZZ1,A,,,\n"), false); err == nil || len(m.byID) != 0 {
		t.Fatalf("a failing write must surface and leave nothing: %v", err)
	}
}

func TestCompanyImportCapsListedErrorsButCountsAll(t *testing.T) {
	var b strings.Builder
	b.WriteString(companyHeader)
	for i := 0; i < 60; i++ {
		b.WriteString("NOPE,A,,,\n") // each is unknown, all but the first are duplicates too
	}
	_, err := importer(newMemCompanies(), "ZZZ1").Import(context.Background(), "u", []byte(b.String()), true)
	var inv *market.CompanyImportInvalid
	if !errors.As(err, &inv) || inv.Count < 60 || len(inv.Rows) != 50 {
		t.Fatalf("%v", err)
	}
}

func TestCompanyImportDryRunAndCatalog(t *testing.T) {
	m, ctx := newMemCompanies(), context.Background()
	res, err := importer(m, "ZZZ1").Import(ctx, "u", []byte(companyHeader+"ZZZ1,A,,,\n"), true)
	if err != nil || res.Rows != 1 || len(m.byID) != 0 {
		t.Fatalf("dry run wrote or failed: %+v %v %v", res, err, m.byID)
	}
	if _, err := importer(m).Import(ctx, "u", []byte(companyHeader+"ZZZ1,A,,,\n"), false); !errors.Is(err, market.ErrCatalogUnavailable) {
		t.Fatalf("no listing: %v", err)
	}
	if _, err := importer(m, "ZZZ1").Import(ctx, "u", []byte("a,b\n"), false); !errors.Is(err, market.ErrImportHeader) {
		t.Fatalf("header: %v", err)
	}
}

func TestCompanyQueryCacheAside(t *testing.T) {
	m, ctx := newMemCompanies(), context.Background()
	sector := "Sector A"
	shares := int64(10)
	m.byID["ZZZ1"] = market.Company{Symbol: "ZZZ1", Sector: &sector, SharesOutstanding: &shares}
	m.byID["ZZZ2"] = market.Company{Symbol: "ZZZ2", Sector: &sector}
	m.byID["ZZZ3"] = market.Company{Symbol: "ZZZ3"}
	q := NewCompanyService(m, m)

	for i := 0; i < 2; i++ {
		if c, err := q.Get(ctx, "ZZZ1"); err != nil || c.Symbol != "ZZZ1" {
			t.Fatalf("%+v %v", c, err)
		}
	}
	if m.storeGets != 1 {
		t.Fatalf("second read must come from the cache, store read %d times", m.storeGets)
	}
	if _, err := q.Get(ctx, "NOPE"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("%v", err)
	}
	s, err := q.Sectors(ctx)
	if err != nil || len(s) != 1 || s[0].Sector != "Sector A" || s[0].Count != 2 || m.summary == nil {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestBoardSectorAndCap(t *testing.T) {
	m := newMemCompanies()
	banks, steel := "Ngân hàng", "Thép"
	for sym, c := range map[string]market.CompanySummary{
		"ACB": {Sector: &banks, Shares: i64(1_000_000)}, // price 99? no data: cap unknown
		"FPT": {Sector: &banks, Shares: i64(2_000)},     // 103 -> 206,000,000
		"HPG": {Sector: &steel, Shares: i64(10_000)},    // 25.25 -> 252,500,000
		"VCB": {Sector: &steel},                         // no shares: cap unknown
	} {
		m.byID[sym] = market.Company{Symbol: sym, Sector: c.Sector, SharesOutstanding: c.Shares}
	}
	b, ctx := boardFixture().WithCompanies(NewCompanyService(m, m)), context.Background()

	p, _ := b.Board(ctx, market.BoardFilter{Sector: " Ngân hàng "})
	if got := symbols(p); strings.Join(got, ",") != "ACB,FPT" {
		t.Fatalf("sector (trimmed, exact): %v", got)
	}
	if p, _ := b.Board(ctx, market.BoardFilter{Sector: "ngân hàng"}); p.Total != 0 {
		t.Fatalf("sector match is exact: %v", symbols(p))
	}
	if p.Items[1].MarketCap == nil || *p.Items[1].MarketCap != 206_000_000 || *p.Items[1].Sector != banks || p.Items[0].MarketCap != nil {
		t.Fatalf("%+v", p.Items)
	}
	p, _ = b.Board(ctx, market.BoardFilter{MinCap: f64(210_000_000)})
	if got := symbols(p); strings.Join(got, ",") != "HPG" {
		t.Fatalf("min cap drops unknown and small: %v", got)
	}
	p, _ = b.Board(ctx, market.BoardFilter{MinCap: f64(1), MaxCap: f64(210_000_000)})
	if got := symbols(p); strings.Join(got, ",") != "FPT" {
		t.Fatalf("max cap: %v", got)
	}
	p, _ = b.Board(ctx, market.BoardFilter{Sort: market.SortCap, Desc: true})
	if got := symbols(p); strings.Join(got, ",") != "HPG,FPT,ACB,SHB,VCB" {
		t.Fatalf("sort by cap, unknown last: %v", got)
	}
	if (market.BoardFilter{MinCap: f64(5), MaxCap: f64(1)}).Validate() == nil || (market.BoardFilter{Sector: strings.Repeat("a", 81)}).Validate() == nil ||
		(market.BoardFilter{Sort: market.SortCap}).Validate() != nil {
		t.Fatal("validate")
	}
}

func i64(v int64) *int64 { return &v }
