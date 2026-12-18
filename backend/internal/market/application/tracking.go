package application

import (
	"context"
	"sort"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Tracker turns "someone opened this symbol" requests into the worker's dynamic symbol list.
type Tracker struct {
	queue out.TrackQueue
	max   int
	ttl   time.Duration
	now   func() time.Time
}

// NewTracker keeps at most max dynamic symbols, each for ttl after it was last requested.
func NewTracker(q out.TrackQueue, max int, ttl time.Duration) *Tracker {
	return &Tracker{queue: q, max: max, ttl: ttl, now: time.Now}
}

// Dynamic returns the requested symbols to track now (newest request first, capped), skipping the
// static ones, and forgets expired requests.
func (t *Tracker) Dynamic(ctx context.Context, static []string) ([]string, error) {
	reqs, err := t.queue.Requested(ctx)
	if err != nil {
		return nil, err
	}
	isStatic := make(map[string]bool, len(static))
	for _, s := range static {
		isStatic[s] = true
	}
	var live []market.TrackRequest
	var stale []string
	for _, r := range reqs {
		switch {
		case t.now().Sub(r.LastSeen) > t.ttl:
			stale = append(stale, r.Symbol)
		case !isStatic[r.Symbol] && market.ValidSymbol(r.Symbol):
			live = append(live, r)
		}
	}
	if len(stale) > 0 {
		if err := t.queue.Forget(ctx, stale...); err != nil {
			return nil, err
		}
	}
	sort.Slice(live, func(i, j int) bool { return live[i].LastSeen.After(live[j].LastSeen) })
	if len(live) > t.max {
		live = live[:t.max]
	}
	out := make([]string, len(live))
	for i, r := range live {
		out[i] = r.Symbol
	}
	sort.Strings(out)
	return out, nil
}
