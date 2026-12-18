package application

import (
	"context"
	"errors"
	"testing"

	"stock-analysis/backend/internal/news/domain"
)

func TestArticlesSearchesOnceThenCaches(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	d, err := e.svc.Articles(ctx, "fpt")
	if err != nil {
		t.Fatal(err)
	}
	if d.Symbol != "FPT" || len(d.Articles) != 3 {
		t.Fatalf("digest: %+v", d)
	}
	// Newest dated article first, the undated listing page last.
	if d.Articles[0].URL != "https://vietstock.vn/a2" || d.Articles[2].URL != "https://cafef.vn/fpt.html" {
		t.Fatalf("order: %v", d.Articles)
	}
	q := e.search.last
	if q.Query != "FPT FPT" || q.Location != "VN" || q.Language != "vi" || q.RecencyMinutes != 30*24*60 || len(q.Domains) != 1 {
		t.Fatalf("query: %+v", q)
	}
	if len(e.store.articles["FPT"]) != 3 {
		t.Fatal("articles not stored")
	}
	if _, err := e.svc.Articles(ctx, "FPT"); err != nil {
		t.Fatal(err)
	}
	if e.search.calls != 1 {
		t.Fatalf("searched %d times, want 1 (second read from cache)", e.search.calls)
	}
}

func TestArticlesUnknownSymbolSpendsNoQuota(t *testing.T) {
	e := newEnv()
	_, err := e.svc.Articles(context.Background(), "ZZZ")
	if !errors.Is(err, domain.ErrUnknownSymbol) {
		t.Fatalf("want ErrUnknownSymbol, got %v", err)
	}
	if e.search.calls != 0 {
		t.Fatal("searched an unlisted symbol")
	}
}

func TestArticlesNotConfigured(t *testing.T) {
	e := newEnv()
	e.search.configured = false
	if _, err := e.svc.Articles(context.Background(), "FPT"); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}

func TestArticlesInvalidSymbol(t *testing.T) {
	e := newEnv()
	if _, err := e.svc.Articles(context.Background(), "FPT OR 1=1"); !errors.Is(err, domain.ErrInvalidSymbol) {
		t.Fatalf("want ErrInvalidSymbol, got %v", err)
	}
}

func TestArticlesSourceErrorsPassThrough(t *testing.T) {
	for _, want := range []error{domain.ErrQuota, domain.ErrBusy} {
		e := newEnv()
		e.search.err = want
		if _, err := e.svc.Articles(context.Background(), "FPT"); !errors.Is(err, want) {
			t.Fatalf("want %v, got %v", want, err)
		}
		if e.cache.sets != 0 {
			t.Fatal("a failed search was cached")
		}
	}
	e := newEnv()
	e.search.err = errors.New("boom")
	if _, err := e.svc.Articles(context.Background(), "FPT"); !errors.Is(err, domain.ErrSourceFailed) {
		t.Fatalf("want ErrSourceFailed, got %v", err)
	}
}

func TestDedicatedDomainsGetTheirOwnSearch(t *testing.T) {
	e := newEnv()
	e.svc.Cfg.Dedicated = []string{"dnse.com.vn"}
	if _, err := e.svc.Articles(context.Background(), "FPT"); err != nil {
		t.Fatal(err)
	}
	if e.search.calls != 2 {
		t.Fatalf("searched %d times, want the main and the dedicated search", e.search.calls)
	}
}
