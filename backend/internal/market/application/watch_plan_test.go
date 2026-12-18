package application

import (
	"slices"
	"testing"

	market "stock-analysis/backend/internal/market/domain"
)

func ws(pairs ...any) []market.WatchedSymbol {
	var out []market.WatchedSymbol
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, market.WatchedSymbol{Symbol: pairs[i].(string), Watchers: pairs[i+1].(int)})
	}
	return out
}

func TestPlanWatchedRanksByWatchersThenSymbol(t *testing.T) {
	// Only two free realtime slots (budget 4, two static): the most watched win; ties go alphabetically.
	p := PlanWatched([]string{"FPT", "HPG"}, ws("ZZZ", 1, "AAA", 1, "MWG", 5, "VIC", 1), 4, 100)
	if !slices.Equal(p.Realtime, []string{"FPT", "HPG", "MWG", "AAA"}) {
		t.Fatalf("realtime=%v", p.Realtime)
	}
	if !slices.Equal(p.WatchedREST, []string{"VIC", "ZZZ"}) {
		t.Fatalf("rest=%v", p.WatchedREST)
	}
	if !slices.Equal(p.WatchedRealtime, []string{"MWG", "AAA"}) {
		t.Fatalf("watched realtime=%v", p.WatchedRealtime)
	}
}

func TestPlanWatchedIsDeterministicAcrossInputOrder(t *testing.T) {
	a := PlanWatched(nil, ws("B", 1, "A", 1, "C", 1), 2, 100)
	b := PlanWatched(nil, ws("C", 1, "B", 1, "A", 1), 2, 100)
	if !slices.Equal(a.Realtime, b.Realtime) || !slices.Equal(a.Realtime, []string{"A", "B"}) {
		t.Fatalf("a=%v b=%v", a.Realtime, b.Realtime)
	}
}

func TestPlanWatchedSkipsStaticDuplicatesAndInvalid(t *testing.T) {
	p := PlanWatched([]string{"FPT"}, ws("FPT", 9, "ACB", 1, "ACB", 1, "bad sym", 3, "VCB", 0), 50, 100)
	if !slices.Equal(p.Realtime, []string{"FPT", "ACB"}) || len(p.WatchedREST) != 0 {
		t.Fatalf("%+v", p)
	}
}

func TestPlanWatchedStaticNeverEvictedAndTotalCap(t *testing.T) {
	p := PlanWatched([]string{"A", "B", "C"}, ws("X", 9), 2, 100) // budget already used up by static
	if !slices.Equal(p.Realtime, []string{"A", "B", "C"}) || !slices.Equal(p.WatchedREST, []string{"X"}) {
		t.Fatalf("%+v", p)
	}
	p = PlanWatched(nil, ws("A", 3, "B", 2, "C", 1), 50, 2)
	if len(p.Watched()) != 2 || slices.Contains(p.Watched(), "C") {
		t.Fatalf("watchedMax not applied: %+v", p)
	}
}
