package application

import (
	"context"
	"reflect"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestFold(t *testing.T) {
	if got := Fold("Ngân Hàng Đầu Tư Á Châu"); got != "ngan hang dau tu a chau" {
		t.Fatalf("got %q", got)
	}
}

func TestSearchRanksAndFilters(t *testing.T) {
	svc := NewCatalogService(&memCatalog{items: sample})
	ctx := context.Background()

	// accent-insensitive name search
	p, err := svc.Search(ctx, market.CatalogFilter{Query: "ngan hang"})
	if err != nil || p.Total != 2 {
		t.Fatalf("name search: %+v %v", p, err)
	}
	// exact symbol ranks before partial matches
	p, _ = svc.Search(ctx, market.CatalogFilter{Query: "fpt"})
	if p.Total != 1 || p.Items[0].Symbol != "FPT" {
		t.Fatalf("symbol search: %+v", p)
	}
	// filters
	p, _ = svc.Search(ctx, market.CatalogFilter{MarketID: "STX"})
	if p.Total != 1 || p.Items[0].Symbol != "SHB" {
		t.Fatalf("market filter: %+v", p)
	}
	p, _ = svc.Search(ctx, market.CatalogFilter{GroupID: "EF"})
	if p.Total != 1 || p.Items[0].Symbol != "E1VFVN30" {
		t.Fatalf("group filter: %+v", p)
	}
	p, _ = svc.Search(ctx, market.CatalogFilter{Index: "VN30"})
	if p.Total != 2 {
		t.Fatalf("index filter: %+v", p)
	}
	// paging
	p, _ = svc.Search(ctx, market.CatalogFilter{Page: 2, PageSize: 3})
	if p.Total != 4 || len(p.Items) != 1 || p.Items[0].Symbol != "SHB" {
		t.Fatalf("paging: %+v", p)
	}
}

func TestSearchWithoutCatalogIsNoData(t *testing.T) {
	_, err := NewCatalogService(&memCatalog{}).Search(context.Background(), market.CatalogFilter{})
	if err != market.ErrNoData {
		t.Fatalf("got %v", err)
	}
}

func TestLookup(t *testing.T) {
	svc := NewCatalogService(&memCatalog{items: sample})
	if it, err := svc.Lookup(context.Background(), "FPT"); err != nil || it.Symbol != "FPT" {
		t.Fatalf("%+v %v", it, err)
	}
	if _, err := svc.Lookup(context.Background(), "ZZZ"); err != market.ErrNoData {
		t.Fatalf("got %v", err)
	}
}

func TestCatalogSyncMergesAndSorts(t *testing.T) {
	var many []market.Instrument
	for _, s := range []string{"ZZZ", "AAA", "MMM"} {
		many = append(many, market.Instrument{Symbol: s, MarketID: "STO", SecurityGroupID: "ST"})
	}
	cache := &memCatalog{}
	n, err := NewCatalogSyncer(&pagedSource{items: many}, cache, time.Hour).Sync(context.Background())
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := []string{cache.items[0].Symbol, cache.items[1].Symbol, cache.items[2].Symbol}
	if !reflect.DeepEqual(got, []string{"AAA", "MMM", "ZZZ"}) {
		t.Fatalf("not sorted: %v", got)
	}
}

func TestCatalogSyncFailsOnEmpty(t *testing.T) {
	if _, err := NewCatalogSyncer(&pagedSource{}, &memCatalog{}, time.Hour).Sync(context.Background()); err == nil {
		t.Fatal("an empty listing must not replace the cache")
	}
}
