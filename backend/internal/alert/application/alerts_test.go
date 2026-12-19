package application

import (
	"context"
	"errors"
	"testing"

	"stock-analysis/backend/internal/alert/domain"
)

func TestCreate(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	for _, c := range []struct {
		name   string
		symbol string
		kind   domain.Kind
		th     float64
		want   error
	}{
		{"ok above", " fpt ", domain.PriceAbove, 110, nil},
		{"bad symbol", "F P", domain.PriceAbove, 110, domain.ErrInvalidSymbol},
		{"bad kind", "FPT", "x", 110, domain.ErrInvalidKind},
		{"bad threshold", "FPT", domain.PriceAbove, 0, domain.ErrInvalidThreshold},
		{"unknown symbol", "ZZZ", domain.PriceAbove, 110, domain.ErrUnknownSymbol},
		{"already met above", "FPT", domain.PriceAbove, 100, domain.ErrAlreadyMet},
		{"already met below", "FPT", domain.PriceBelow, 105, domain.ErrAlreadyMet},
		{"duplicate", "FPT", domain.PriceAbove, 110.001, domain.ErrDuplicate},
		{"volume ok", "FPT", domain.VolumeSpike, 2, nil},
		{"news ignores threshold", "FPT", domain.News, 5, nil},
		{"limit", "VNM", domain.PriceAbove, 10, domain.ErrTooManyAlerts},
	} {
		_, err := f.svc.Create(ctx, "u1", c.symbol, c.kind, c.th, false, "en")
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
	list, _ := f.svc.List(ctx, "u1")
	if len(list) != 3 || list[0].Symbol != "FPT" || list[0].Threshold != 110 || list[0].Locale != "en" {
		t.Fatalf("%+v", list)
	}
	if len(f.pub.last) != 1 || f.pub.last[0] != (domain.SymbolCount{Symbol: "FPT", Users: 1}) {
		t.Fatalf("published %+v", f.pub.last)
	}
}

func TestCreateCatalogUnavailable(t *testing.T) {
	f := newFixture()
	f.svc.Symbols = fakeDir{err: domain.ErrCatalogUnavailable}
	if _, err := f.svc.Create(context.Background(), "u1", "FPT", domain.News, 0, false, ""); !errors.Is(err, domain.ErrCatalogUnavailable) {
		t.Fatal(err)
	}
}

func TestUpdateRulesAndOwnership(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	a, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 110, false, "vi")
	ptr := func(v float64) *float64 { return &v }
	yes, no := true, false

	if _, err := f.svc.Update(ctx, "u2", a.ID, domain.Patch{Email: &yes}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user: %v", err)
	}
	if err := f.svc.Delete(ctx, "u2", a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user delete: %v", err)
	}
	if _, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Threshold: ptr(-1)}); !errors.Is(err, domain.ErrInvalidThreshold) {
		t.Fatalf("bad threshold: %v", err)
	}
	if _, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Threshold: ptr(99)}); !errors.Is(err, domain.ErrAlreadyMet) {
		t.Fatalf("already met: %v", err)
	}
	got, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Threshold: ptr(120.004), Email: &yes})
	if err != nil || got.Threshold != 120 || !got.Email {
		t.Fatalf("%+v %v", got, err)
	}

	// A fired price alert re-arms only when the condition no longer holds.
	f.repo.alerts[a.ID].Active = false
	f.market.quotes["FPT"] = domain.Quote{Last: 125, Time: t0}
	if _, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Active: &yes}); !errors.Is(err, domain.ErrAlreadyMet) {
		t.Fatalf("re-arm while met: %v", err)
	}
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	if got, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Active: &yes}); err != nil || !got.Active {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err := f.svc.Update(ctx, "u1", a.ID, domain.Patch{Active: &no}); err != nil || got.Active {
		t.Fatalf("%+v %v", got, err)
	}

	if err := f.svc.Delete(ctx, "u1", a.ID); err != nil {
		t.Fatal(err)
	}
	if len(f.pub.last) != 0 {
		t.Fatalf("published %+v after delete", f.pub.last)
	}
}

func TestNotificationsAndMarkRead(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	a, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 110, false, "vi")
	f.svc.fire(ctx, domain.Fire{Alert: a, Ref: "r1", Value: 111})
	list, unread, err := f.svc.Notifications(ctx, "u1")
	if err != nil || len(list) != 1 || unread != 1 {
		t.Fatalf("%+v %d %v", list, unread, err)
	}
	if _, unread, _ := f.svc.Notifications(ctx, "u2"); unread != 0 {
		t.Fatal("other user sees notifications")
	}
	if err := f.svc.MarkRead(ctx, "u1", t0); err != nil {
		t.Fatal(err)
	}
	if _, unread, _ := f.svc.Notifications(ctx, "u1"); unread != 0 {
		t.Fatalf("unread %d", unread)
	}
}
