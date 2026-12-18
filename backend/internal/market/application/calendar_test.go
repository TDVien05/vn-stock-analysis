package application

import (
	"context"
	"errors"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeCalSrc struct {
	dates      []string
	datesErr   error
	session    market.TradingSession
	sessionErr error
}

func (f *fakeCalSrc) WorkingDates(context.Context) ([]string, error) { return f.dates, f.datesErr }
func (f *fakeCalSrc) TradingSession(context.Context, string, string) (market.TradingSession, error) {
	return f.session, f.sessionErr
}

type memCalStore struct{ snap *market.CalendarSnapshot }

func (m *memCalStore) SaveCalendar(_ context.Context, s market.CalendarSnapshot, _ time.Duration) error {
	m.snap = &s
	return nil
}
func (m *memCalStore) GetCalendar(context.Context) (market.CalendarSnapshot, error) {
	if m.snap == nil {
		return market.CalendarSnapshot{}, market.ErrNoData
	}
	return *m.snap, nil
}

func ict(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, market.VNZone)
	if err != nil {
		panic(err)
	}
	return t
}

// Wednesday 2026-12-16 is a holiday in this made-up list; Saturday/Sunday are not listed.
var testDates = []string{"2026-12-14", "2026-12-15", "2026-12-17", "2026-12-18", "2026-12-21"}

func newCal(src *fakeCalSrc, now string) (*Calendar, *memCalStore) {
	st := &memCalStore{}
	c := NewCalendar(src, st, time.Hour)
	c.now = func() time.Time { return ict(now) }
	return c, st
}

func TestHolidayInsideRangeIsNotAWorkingDay(t *testing.T) {
	c, _ := newCal(&fakeCalSrc{dates: testDates}, "2026-12-14 10:00:00")
	if err := c.SyncDays(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.IsWorkingDay(ict("2026-12-16 10:00:00")) {
		t.Fatal("a weekday missing from the DNSE list is a holiday")
	}
	if !c.IsWorkingDay(ict("2026-12-17 10:00:00")) || c.IsWorkingDay(ict("2026-12-19 10:00:00")) {
		t.Fatal("listed day must work, Saturday must not")
	}
}

func TestOutsideKnownRangeFallsBackToWeekdays(t *testing.T) {
	c, _ := newCal(&fakeCalSrc{dates: testDates}, "2026-12-14 10:00:00")
	_ = c.SyncDays(context.Background())
	if !c.IsWorkingDay(ict("2026-12-23 10:00:00")) || c.IsWorkingDay(ict("2026-12-26 10:00:00")) {
		t.Fatal("after the last listed date it is Mon-Fri")
	}
	empty, _ := newCal(&fakeCalSrc{}, "2026-12-14 10:00:00") // never synced
	if !empty.IsWorkingDay(ict("2026-12-14 10:00:00")) || empty.IsWorkingDay(ict("2026-12-13 10:00:00")) {
		t.Fatal("before the first sync it is Mon-Fri")
	}
}

func TestTradingFollowsSessionAndFallsBackToWindow(t *testing.T) {
	src := &fakeCalSrc{dates: testDates, session: market.TradingSession{SessionID: "40", EventID: "AB1", Time: ict("2026-12-14 09:15:00")}}
	c, _ := newCal(src, "2026-12-14 10:00:00")
	_ = c.SyncDays(context.Background())
	_ = c.SyncSession(context.Background())
	if !c.Trading(ict("2026-12-14 10:00:00")) || !c.Continuous(ict("2026-12-14 10:00:00")) {
		t.Fatal("continuous session is trading")
	}
	src.session = market.TradingSession{SessionID: "40", EventID: "AW8", Time: ict("2026-12-14 11:30:00")}
	_ = c.SyncSession(context.Background())
	if c.Trading(ict("2026-12-14 12:00:00")) {
		t.Fatal("lunch break is not trading")
	}
	// Holiday: even a session event saying "continuous" must not count.
	c.set(market.CalendarSnapshot{WorkingDates: testDates, Session: &market.TradingSession{SessionID: "40", Time: ict("2026-12-16 10:00:00")}})
	if c.Trading(ict("2026-12-16 10:30:00")) {
		t.Fatal("holiday is never trading")
	}
	// DNSE never answered: the rough window decides.
	never, _ := newCal(&fakeCalSrc{}, "2026-12-14 10:00:00")
	if !never.Trading(ict("2026-12-14 10:00:00")) || never.Trading(ict("2026-12-14 20:00:00")) {
		t.Fatal("without data, window 08:45-15:15 decides")
	}
}

func TestSyncFailureKeepsPreviousData(t *testing.T) {
	src := &fakeCalSrc{dates: testDates}
	c, st := newCal(src, "2026-12-14 10:00:00")
	if err := c.SyncDays(context.Background()); err != nil {
		t.Fatal(err)
	}
	src.datesErr = errors.New("boom")
	if err := c.SyncDays(context.Background()); err == nil {
		t.Fatal("error must be reported")
	}
	if c.IsWorkingDay(ict("2026-12-16 10:00:00")) || len(st.snap.WorkingDates) != len(testDates) {
		t.Fatal("previous list must survive a failed refresh")
	}
	src.datesErr, src.dates = nil, nil
	if err := c.SyncDays(context.Background()); err == nil {
		t.Fatal("an empty list must not replace a good one")
	}
	src.sessionErr = market.ErrNoData
	if err := c.SyncSession(context.Background()); err != nil {
		t.Fatalf("no session event is not an error: %v", err)
	}
}

func TestStatusAndNextWorkingDate(t *testing.T) {
	c, _ := newCal(&fakeCalSrc{dates: testDates}, "2026-12-15 10:00:00")
	_ = c.SyncDays(context.Background())
	if got := c.Status(ict("2026-12-15 20:00:00")).NextWorkingDate; got != "2026-12-17" {
		t.Fatalf("next working date skips the holiday: %s", got)
	}
	if got := c.Status(ict("2026-12-21 20:00:00")).NextWorkingDate; got != "2026-12-22" {
		t.Fatalf("past the list it is the next weekday: %s", got)
	}
}

func TestMarketStatusWithoutSnapshotStillAnswers(t *testing.T) {
	m := NewMarketStatus(&memCalStore{})
	m.now = func() time.Time { return ict("2026-12-13 10:00:00") } // Sunday
	s, err := m.Status(context.Background())
	if err != nil || s.Open || s.WorkingDay || s.Phase != market.PhaseNonWorking {
		t.Fatalf("%+v err %v", s, err)
	}
}
