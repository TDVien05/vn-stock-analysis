package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// The board that decides "is the market open": HOSE, regular lots.
const (
	calendarBoard = "G1"
	calendarGroup = "STO"
)

// Calendar knows which days are working days and which phase the market is in. The worker keeps it
// fresh from DNSE; with no data it falls back to weekdays and a rough time window.
type Calendar struct {
	src   out.CalendarSource
	store out.CalendarStore
	ttl   time.Duration
	now   func() time.Time

	mu   sync.RWMutex
	snap market.CalendarSnapshot
	days map[string]bool
}

// NewCalendar builds the worker-side calendar.
func NewCalendar(src out.CalendarSource, store out.CalendarStore, ttl time.Duration) *Calendar {
	return &Calendar{src: src, store: store, ttl: ttl, now: time.Now}
}

// calendarFrom builds a read-only calendar from a stored snapshot (API side).
func calendarFrom(s market.CalendarSnapshot, now func() time.Time) *Calendar {
	c := &Calendar{now: now}
	c.set(s)
	return c
}

func (c *Calendar) set(s market.CalendarSnapshot) {
	days := make(map[string]bool, len(s.WorkingDates))
	for _, d := range s.WorkingDates {
		days[d] = true
	}
	c.mu.Lock()
	c.snap, c.days = s, days
	c.mu.Unlock()
}

// SyncDays refreshes the working dates. On failure the previous list is kept.
func (c *Calendar) SyncDays(ctx context.Context) error {
	dates, err := c.src.WorkingDates(ctx)
	if err != nil {
		return fmt.Errorf("fetch working dates: %w", err)
	}
	if len(dates) == 0 {
		return errors.New("fetch working dates: empty list")
	}
	slices.Sort(dates)
	c.mu.RLock()
	s := c.snap
	c.mu.RUnlock()
	s.WorkingDates, s.FetchedAt = dates, c.now()
	return c.publish(ctx, s)
}

// SyncSession refreshes the latest session event. No event keeps the previous one.
func (c *Calendar) SyncSession(ctx context.Context) error {
	ts, err := c.src.TradingSession(ctx, calendarBoard, calendarGroup)
	if errors.Is(err, market.ErrNoData) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("fetch trading session: %w", err)
	}
	c.mu.RLock()
	s := c.snap
	c.mu.RUnlock()
	s.Session, s.FetchedAt = &ts, c.now()
	return c.publish(ctx, s)
}

func (c *Calendar) publish(ctx context.Context, s market.CalendarSnapshot) error {
	c.set(s)
	return c.store.SaveCalendar(ctx, s, c.ttl)
}

// IsWorkingDay reports whether the exchange trades on that day. Inside the known range the DNSE
// list decides (so holidays are honoured); outside it, or before the first sync, it is Mon-Fri.
func (c *Calendar) IsWorkingDay(t time.Time) bool {
	t = t.In(market.VNZone)
	day := t.Format("2006-01-02")
	c.mu.RLock()
	defer c.mu.RUnlock()
	if n := len(c.snap.WorkingDates); n > 0 && day >= c.snap.WorkingDates[0] && day <= c.snap.WorkingDates[n-1] {
		return c.days[day]
	}
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

// Phase is where the market is at t.
func (c *Calendar) Phase(t time.Time) market.Phase {
	c.mu.RLock()
	s := c.snap.Session
	c.mu.RUnlock()
	return market.PhaseOf(t, c.IsWorkingDay(t), s)
}

// Trading reports whether the market is matching orders at t. While DNSE has said nothing today
// (Phase unknown) it falls back to the rough window, so a failing calendar never stops polling.
func (c *Calendar) Trading(t time.Time) bool {
	p := c.Phase(t)
	return p.Trading() || (p == market.PhaseUnknown && market.InTradingWindow(t))
}

// Continuous reports whether continuous matching is running (ticks are expected).
func (c *Calendar) Continuous(t time.Time) bool { return c.Phase(t) == market.PhaseContinuous }

// Status is the API view.
func (c *Calendar) Status(t time.Time) market.MarketStatus {
	c.mu.RLock()
	snap := c.snap
	c.mu.RUnlock()
	st := market.MarketStatus{
		Phase:      c.Phase(t),
		WorkingDay: c.IsWorkingDay(t),
		FetchedAt:  snap.FetchedAt,
	}
	st.Open = c.Trading(t)
	if snap.Session != nil {
		at := snap.Session.Time
		st.SessionTime = &at
	}
	st.NextWorkingDate = c.nextWorkingDate(t)
	return st
}

func (c *Calendar) nextWorkingDate(t time.Time) string {
	today := t.In(market.VNZone).Format("2006-01-02")
	c.mu.RLock()
	for _, d := range c.snap.WorkingDates {
		if d > today {
			c.mu.RUnlock()
			return d
		}
	}
	c.mu.RUnlock()
	for i := 1; i <= 7; i++ { // list unknown or exhausted: next weekday
		d := t.In(market.VNZone).AddDate(0, 0, i)
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			return d.Format("2006-01-02")
		}
	}
	return ""
}

// MarketStatus implements in.MarketStatusQuery by reading what the worker stored.
type MarketStatus struct {
	store out.CalendarStore
	now   func() time.Time
}

var _ in.MarketStatusQuery = (*MarketStatus)(nil)

// NewMarketStatus returns the read-side service.
func NewMarketStatus(store out.CalendarStore) *MarketStatus {
	return &MarketStatus{store: store, now: time.Now}
}

// Status answers from the stored snapshot. Without one it still answers from weekdays and the rough
// time window (phase "unknown" or a weekday guess), never an error the page would have to handle.
func (m *MarketStatus) Status(ctx context.Context) (market.MarketStatus, error) {
	snap, err := m.store.GetCalendar(ctx)
	if err != nil && !errors.Is(err, market.ErrNoData) {
		return market.MarketStatus{}, err
	}
	return calendarFrom(snap, m.now).Status(m.now()), nil
}
