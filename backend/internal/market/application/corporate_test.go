package application

import (
	"context"
	"errors"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

type memCorporate struct {
	snap *market.CorporateSnapshot
}

func (m *memCorporate) SaveCorporate(_ context.Context, s market.CorporateSnapshot, _ time.Duration) error {
	m.snap = &s
	return nil
}

func (m *memCorporate) GetCorporate(context.Context) (market.CorporateSnapshot, error) {
	if m.snap == nil {
		return market.CorporateSnapshot{}, market.ErrNoData
	}
	return *m.snap, nil
}

type fakeCorporate struct {
	items []market.CorporateAction
	err   error
}

func (f fakeCorporate) CorporateActions(context.Context) ([]market.CorporateAction, error) {
	return f.items, f.err
}

func TestCorporateSyncFailureKeepsPreviousSnapshot(t *testing.T) {
	st := &memCorporate{}
	ok := NewCorporateSyncer(fakeCorporate{items: []market.CorporateAction{{Symbol: "ACG", ExDate: "2026-12-30"}}}, st, time.Hour)
	if err := ok.Sync(context.Background()); err != nil || len(st.snap.Actions) != 1 {
		t.Fatalf("%v %+v", err, st.snap)
	}
	bad := NewCorporateSyncer(fakeCorporate{err: errors.New("upstream error")}, st, time.Hour)
	if err := bad.Sync(context.Background()); err == nil || len(st.snap.Actions) != 1 {
		t.Fatalf("a failed sync must not wipe the store: %v", err)
	}
}

func TestCorporateEventsFilterSortDedupe(t *testing.T) {
	fetched := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	a := market.CorporateAction{Symbol: "ACG", Name: "Dividend", ExDate: "2026-12-25", RecordDate: "2026-12-26"}
	st := &memCorporate{snap: &market.CorporateSnapshot{FetchedAt: fetched, Actions: []market.CorporateAction{
		a,
		{Symbol: "ACG", Name: "Meeting", ExDate: "2026-12-20"},
		a, // exact duplicate
		{Symbol: "ACG", Name: "Old", ExDate: "2026-12-10", RecordDate: "2026-12-11", ProcessDate: "2026-12-18"},
		{Symbol: "ACG", Name: "Paying today", ExDate: "2026-12-10", ProcessDate: "2026-12-19"},
		{Symbol: "HPG", Name: "Other", ExDate: "2026-12-22"},
	}}}
	q := NewCorporateQuery(st)
	q.now = func() time.Time { return time.Date(2026, 12, 19, 8, 0, 0, 0, market.VNZone) }
	got, at, err := q.Events(context.Background(), "ACG")
	if err != nil || !at.Equal(fetched) || len(got) != 3 || got[0].Name != "Paying today" || got[1].Name != "Meeting" || got[2] != a {
		t.Fatalf("%+v at %s err %v", got, at, err)
	}
	if none, _, err := q.Events(context.Background(), "VNM"); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("unknown symbol: %v %v", none, err)
	}
}

func TestCorporateEventsNoDataBeforeFirstSync(t *testing.T) {
	if _, _, err := NewCorporateQuery(&memCorporate{}).Events(context.Background(), "ACG"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("got %v", err)
	}
}
