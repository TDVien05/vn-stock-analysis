package domain

import (
	"slices"
	"testing"
	"time"
)

func TestAssessData(t *testing.T) {
	// at reads a Vietnam-time (UTC+7) timestamp.
	at := func(s string) time.Time {
		t.Helper()
		v, err := time.ParseInLocation("2006-01-02 15:04", s, vnZone)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	// clock is the normal state: calendar and phase known, the index cache filled 10 minutes before now.
	clock := func(now, last string, started, trading bool) MarketClock {
		n := at(now)
		c := MarketClock{Now: n, CalendarKnown: true, PhaseKnown: true, Started: started, Trading: trading, LastSessionFetched: n.Add(-10 * time.Minute)}
		if last != "" {
			c.LastSession = at(last + " 00:00")
		}
		return c
	}
	const (
		sat    = "2026-12-19 10:00" // Saturday, not started
		mon10  = "2026-12-21 10:00" // Monday, trading
		monAft = "2026-12-21 16:00" // Monday, after the close
	)
	sat19 := clock(sat, "2026-12-18", false, false)
	mon := clock(mon10, "2026-12-21", true, true)

	cases := []struct {
		name    string
		bar     time.Time
		fetched time.Time
		clock   MarketClock
		want    DataState
		session string
	}{
		{"1 saturday, last bar closed", at("2026-12-18 00:00"), at("2026-12-18 16:00"), sat19, DataClosed, "2026-12-18"},
		{"2 saturday, bar behind, fetched Wed after close", at("2026-12-16 00:00"), at("2026-12-16 16:38"), sat19, DataStale, "2026-12-18"},
		{"3 saturday, partial bar never refreshed", at("2026-12-18 00:00"), at("2026-12-18 10:30"), sat19, DataStale, "2026-12-18"},
		{"4 holiday on a weekday is not stale", at("2026-12-31 00:00"), at("2026-12-31 16:00"),
			clock("2027-01-01 09:00", "2026-12-31", false, false), DataClosed, "2026-12-31"},
		{"5 trading, bar of today fetched 5 min ago", at("2026-12-21 00:00"), at("2026-12-21 09:55"), mon, DataInProgress, "2026-12-21"},
		{"6 trading, bar behind since Friday", at("2026-12-18 00:00"), at("2026-12-18 16:00"), mon, DataStale, "2026-12-21"},
		{"7 trading, bar behind but cache fresh", at("2026-12-18 00:00"), at("2026-12-21 09:50"), mon, DataNoNewTrades, "2026-12-21"},
		{"8 trading, fetch older than 30 min", at("2026-12-21 00:00"), at("2026-12-21 09:20"), mon, DataStale, "2026-12-21"},
		{"9 after close, final bar fetched after 15:00", at("2026-12-21 00:00"), at("2026-12-21 15:10"),
			clock(monAft, "2026-12-21", true, false), DataClosed, "2026-12-21"},
		{"10 after close 14:55, bar fetched 14:50", at("2026-12-21 00:00"), at("2026-12-21 14:50"),
			clock("2026-12-21 14:55", "2026-12-21", true, false), DataInProgress, "2026-12-21"},
		{"11 after close, fetch at 14:00 is too old", at("2026-12-21 00:00"), at("2026-12-21 14:00"),
			clock(monAft, "2026-12-21", true, false), DataStale, "2026-12-21"},
		{"12 thinly traded, no trade since 9 Dec", at("2026-12-09 00:00"), at("2026-12-21 15:30"),
			clock(monAft, "2026-12-21", true, false), DataNoNewTrades, "2026-12-21"},
		{"13 before open, last session closed", at("2026-12-18 00:00"), at("2026-12-18 16:00"),
			clock("2026-12-21 08:00", "2026-12-18", false, false), DataClosed, "2026-12-18"},
		{"14 calendar unknown, bar provably behind", at("2026-12-16 00:00"), at("2026-12-16 16:00"),
			func() MarketClock { c := sat19; c.CalendarKnown = false; return c }(), DataStale, "2026-12-18"},
		{"15 calendar unknown, bar may be final", at("2026-12-18 00:00"), at("2026-12-18 16:00"),
			func() MarketClock { c := sat19; c.CalendarKnown = false; return c }(), DataUnknown, ""},
		{"16 phase unknown at 10:00 Monday", at("2026-12-18 00:00"), at("2026-12-18 16:00"),
			func() MarketClock { c := clock(mon10, "2026-12-18", false, false); c.PhaseKnown = false; return c }(), DataUnknown, ""},
		{"17 no last session, not started", at("2026-12-18 00:00"), at("2026-12-18 16:00"),
			clock(sat, "", false, false), DataUnknown, ""},
		{"18 index cache older than a day", at("2026-12-18 00:00"), at("2026-12-18 16:00"),
			func() MarketClock {
				c := clock("2026-12-21 08:00", "2026-12-18", false, false)
				c.LastSessionFetched = at("2026-12-20 02:00") // 30 hours before now
				return c
			}(), DataUnknown, ""},
		{"19 never fetched, saturday", at("2026-12-18 00:00"), time.Time{}, sat19, DataStale, "2026-12-18"},
		{"20 UTC bar is the Vietnam date 18", time.Date(2026, 12, 18, 2, 0, 0, 0, time.UTC), at("2026-12-18 16:00"),
			sat19, DataClosed, "2026-12-18"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := AssessData(c.bar, c.fetched, c.clock)
			if got.State != c.want || got.SessionDate != c.session {
				t.Fatalf("got {%s %q}, want {%s %q}", got.State, got.SessionDate, c.want, c.session)
			}
		})
	}
}

func TestMissingIndicatorsNamesChange250OnlyBelow251Bars(t *testing.T) {
	if short := MissingIndicators(ComputeTechnical(rising(247))); !slices.Contains(short, "change250BarsPct") {
		t.Fatalf("247 bars: change250BarsPct should be missing: %v", short)
	}
	if long := MissingIndicators(ComputeTechnical(rising(260))); slices.Contains(long, "change250BarsPct") {
		t.Fatalf("260 bars: change250BarsPct should be computed: %v", long)
	}
}
