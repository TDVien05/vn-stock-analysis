package application

import (
	"context"
	"errors"
	"stock-analysis/backend/internal/watchlist/domain"
	"testing"
)

func TestAddSymbolPublishesWatchedCounts(t *testing.T) {
	s, pub := setup()
	ctx := context.Background()
	a, _ := s.Create(ctx, "alice", "Main")
	b, _ := s.Create(ctx, "bob", "Main")
	if _, err := s.AddSymbol(ctx, "alice", a.ID, " fpt "); err != nil { // normalised to FPT
		t.Fatal(err)
	}
	if _, err := s.AddSymbol(ctx, "bob", b.ID, "FPT"); err != nil {
		t.Fatal(err)
	}
	if len(pub.last) != 1 || pub.last[0].Symbol != "FPT" || pub.last[0].Watchers != 2 {
		t.Fatalf("published %+v", pub.last)
	}
	// Alice stops watching: Bob still does.
	if _, err := s.RemoveSymbol(ctx, "alice", a.ID, "FPT"); err != nil {
		t.Fatal(err)
	}
	if pub.last[0].Watchers != 1 {
		t.Fatalf("published %+v", pub.last)
	}
	if err := s.Delete(ctx, "bob", b.ID); err != nil {
		t.Fatal(err)
	}
	if len(pub.last) != 0 {
		t.Fatalf("deleting the last list must stop watching: %+v", pub.last)
	}
}

func TestOtherUsersListIsNotFound(t *testing.T) {
	s, _ := setup()
	ctx := context.Background()
	a, _ := s.Create(ctx, "alice", "Main")
	checks := map[string]error{}
	_, checks["add"] = s.AddSymbol(ctx, "mallory", a.ID, "FPT")
	_, checks["remove"] = s.RemoveSymbol(ctx, "mallory", a.ID, "FPT")
	_, checks["rename"] = s.Rename(ctx, "mallory", a.ID, "Mine")
	checks["delete"] = s.Delete(ctx, "mallory", a.ID)
	for k, err := range checks {
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s: want ErrNotFound, got %v", k, err)
		}
	}
	if l, _ := s.List(ctx, "mallory"); len(l) != 0 {
		t.Fatalf("mallory sees %v", l)
	}
}

func TestLimitsAndValidation(t *testing.T) {
	s, _ := setup()
	ctx := context.Background()
	a, _ := s.Create(ctx, "alice", "One")
	_, _ = s.Create(ctx, "alice", "Two")
	if _, err := s.Create(ctx, "alice", "Three"); !errors.Is(err, domain.ErrTooManyLists) {
		t.Fatalf("lists limit: %v", err)
	}
	if _, err := s.Create(ctx, "alice", "  "); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("name: %v", err)
	}
	_, _ = s.AddSymbol(ctx, "alice", a.ID, "FPT")
	_, _ = s.AddSymbol(ctx, "alice", a.ID, "HPG")
	if _, err := s.AddSymbol(ctx, "alice", a.ID, "VCB"); !errors.Is(err, domain.ErrTooManyItems) {
		t.Fatalf("items limit: %v", err)
	}
	if l, err := s.AddSymbol(ctx, "alice", a.ID, "FPT"); err != nil || len(l.Items) != 2 {
		t.Fatalf("adding twice must be a no-op: %v %v", l.Items, err)
	}
	if _, err := s.AddSymbol(ctx, "alice", a.ID, "no way"); !errors.Is(err, domain.ErrInvalidSymbol) {
		t.Fatalf("symbol: %v", err)
	}
}

func TestUnknownSymbolAndCatalogUnavailable(t *testing.T) {
	s, pub := setup()
	ctx := context.Background()
	a, _ := s.Create(ctx, "alice", "Main")
	if _, err := s.AddSymbol(ctx, "alice", a.ID, "ZZZ"); !errors.Is(err, domain.ErrUnknownSymbol) {
		t.Fatalf("unknown: %v", err)
	}
	if pub.last != nil {
		t.Fatal("a rejected symbol must not publish")
	}
	s.dir = fakeDir{err: domain.ErrCatalogUnavailable}
	if _, err := s.AddSymbol(ctx, "alice", a.ID, "FPT"); !errors.Is(err, domain.ErrCatalogUnavailable) {
		t.Fatalf("catalog: %v", err)
	}
}
