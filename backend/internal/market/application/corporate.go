package application

import (
	"context"
	"fmt"
	"slices"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// CorporateSyncer copies the upcoming corporate events into the store. Worker only.
type CorporateSyncer struct {
	src   out.CorporateSource
	store out.CorporateStore
	ttl   time.Duration
	now   func() time.Time
}

// NewCorporateSyncer builds the worker-side service. ttl is how long a snapshot stays readable.
func NewCorporateSyncer(src out.CorporateSource, store out.CorporateStore, ttl time.Duration) *CorporateSyncer {
	return &CorporateSyncer{src: src, store: store, ttl: ttl, now: time.Now}
}

// Sync replaces the stored events. On failure the previous snapshot stays.
func (s *CorporateSyncer) Sync(ctx context.Context) error {
	actions, err := s.src.CorporateActions(ctx)
	if err != nil {
		return fmt.Errorf("fetch corporate actions: %w", err)
	}
	return s.store.SaveCorporate(ctx, market.CorporateSnapshot{Actions: actions, FetchedAt: s.now()}, s.ttl)
}

// CorporateQuery implements in.CorporateQuery by reading the store only.
type CorporateQuery struct {
	store out.CorporateStore
	now   func() time.Time
}

var _ in.CorporateQuery = (*CorporateQuery)(nil)

// NewCorporateQuery returns the read-side service.
func NewCorporateQuery(store out.CorporateStore) *CorporateQuery {
	return &CorporateQuery{store: store, now: time.Now}
}

// Events returns the events of symbol sorted by ex-date, without exact duplicates and without events
// whose dates all lie before today (Vietnam date): the stored snapshot may be a day old.
func (q *CorporateQuery) Events(ctx context.Context, symbol string) ([]market.CorporateAction, time.Time, error) {
	snap, err := q.store.GetCorporate(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}
	today := q.now().In(market.VNZone).Format("2006-01-02")
	res := []market.CorporateAction{}
	for _, a := range snap.Actions {
		if a.Symbol == symbol && max(a.ExDate, a.RecordDate, a.ProcessDate) >= today && !slices.Contains(res, a) {
			res = append(res, a)
		}
	}
	slices.SortStableFunc(res, func(a, b market.CorporateAction) int {
		switch {
		case a.ExDate < b.ExDate:
			return -1
		case a.ExDate > b.ExDate:
			return 1
		}
		return 0
	})
	return res, snap.FetchedAt, nil
}
