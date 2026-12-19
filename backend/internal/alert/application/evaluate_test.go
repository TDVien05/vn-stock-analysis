package application

import (
	"context"
	"testing"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

func TestEvaluatePriceFiresOnce(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	a, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 105, true, "vi")
	b, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceBelow, 90, false, "vi")

	f.repo.now = t0.Add(time.Minute)
	f.market.quotes["FPT"] = domain.Quote{Last: 106, High: 106, Low: 99, Time: t0.Add(time.Minute)}
	for i := 0; i < 3; i++ { // repeated passes must not notify again
		if err := f.svc.Evaluate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.repo.notes) != 1 {
		t.Fatalf("notes %d", len(f.repo.notes))
	}
	n := f.repo.notes[0]
	if n.Value != 106 || n.EmailState != "pending" || f.repo.alerts[a.ID].Active || !f.repo.alerts[b.ID].Active {
		t.Fatalf("%+v", n)
	}
}

func TestEvaluateIgnoresOldDataAndMissingQuotes(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 105, false, "vi")
	f.svc.Create(ctx, "u1", "VNM", domain.PriceAbove, 105, false, "vi") // no quote cached
	f.repo.now = t0.Add(time.Hour)
	// A close of 110 produced before the alert was armed.
	f.market.quotes["FPT"] = domain.Quote{Last: 110, High: 110, Time: t0.Add(-time.Hour)}
	f.svc.Evaluate(ctx)
	if len(f.repo.notes) != 0 {
		t.Fatal("fired on old data")
	}
}

func TestEvaluateVolumeOncePerDayThenNextDay(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.svc.Create(ctx, "u1", "FPT", domain.VolumeSpike, 2, false, "vi")
	var bars []domain.DayVolume
	for d := 0; d < 20; d++ {
		bars = append(bars, domain.DayVolume{Day: t0.AddDate(0, 0, d-40).Format("2006-01-02"), Volume: 1000})
	}
	f.market.bars["FPT"] = bars
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Volume: 1500, Time: t0.Add(time.Minute)}
	f.svc.Evaluate(ctx)
	if len(f.repo.notes) != 0 {
		t.Fatal("fired below multiplier")
	}
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Volume: 2500, Time: t0.Add(2 * time.Minute)}
	f.svc.Evaluate(ctx)
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Volume: 3500, Time: t0.Add(3 * time.Minute)}
	f.svc.Evaluate(ctx)
	if len(f.repo.notes) != 1 || f.repo.notes[0].Ref != "2026-12-17" || f.repo.notes[0].Value != 2.5 {
		t.Fatalf("%+v", f.repo.notes)
	}
	next := t0.AddDate(0, 0, 1)
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Volume: 2100, Time: next}
	f.svc.Evaluate(ctx)
	if len(f.repo.notes) != 2 {
		t.Fatalf("next day: %d notes", len(f.repo.notes))
	}
	if f.market.barCall == 0 {
		t.Fatal("daily volumes never read")
	}
}

func TestEvaluateOneSymbolFailingDoesNotStopOthers(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Time: t0}
	f.market.quotes["VNM"] = domain.Quote{Last: 100, Time: t0}
	f.svc.Create(ctx, "u1", "FPT", domain.VolumeSpike, 2, false, "vi")
	f.svc.Create(ctx, "u1", "VNM", domain.PriceAbove, 105, false, "vi")
	f.market.failBar["FPT"] = true
	f.repo.now = t0.Add(time.Minute)
	f.market.quotes["VNM"] = domain.Quote{Last: 106, Time: f.repo.now}
	f.market.quotes["FPT"] = domain.Quote{Last: 100, Volume: 99999, Time: f.repo.now}
	if err := f.svc.Evaluate(ctx); err != nil {
		t.Fatal(err)
	}
	if len(f.repo.notes) != 1 || f.repo.notes[0].Symbol != "VNM" {
		t.Fatalf("%+v", f.repo.notes)
	}
}

func TestEvaluateEditDuringPassDoesNotFire(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	a, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 105, false, "vi")
	stale := *f.repo.alerts[a.ID]
	f.repo.now = t0.Add(time.Minute)
	th := 200.0
	f.svc.Update(ctx, "u1", a.ID, domain.Patch{Threshold: &th})
	if ok, _ := f.repo.Fire(ctx, domain.Fire{Alert: stale, Ref: "x", Value: 106}); ok {
		t.Fatal("fired an alert that was edited")
	}
}
