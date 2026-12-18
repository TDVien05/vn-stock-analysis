package domain

import (
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, VNZone)
	if err != nil {
		panic(err)
	}
	return t
}

func session(sessionID, eventID, when string) *TradingSession {
	return &TradingSession{MarketID: "STO", BoardID: "G1", ProdGroupID: "STO", SessionID: sessionID, EventID: eventID, Time: at(when)}
}

func TestPhaseOf(t *testing.T) {
	const today = "2026-12-14" // a Monday
	cases := []struct {
		name       string
		now        string
		workingDay bool
		s          *TradingSession
		want       Phase
		trading    bool
	}{
		{"holiday ignores any session", today + " 10:00:00", false, session("40", "BB1", today+" 09:15:00"), PhaseNonWorking, false},
		{"opening auction", today + " 09:05:00", true, session("10", "AA1", today+" 09:00:00"), PhaseOpeningAuction, true},
		{"continuous", today + " 10:00:00", true, session("40", "AB1", today+" 09:15:00"), PhaseContinuous, true},
		{"lunch break wins over the session id", today + " 12:00:00", true, session("40", "AW8", today+" 11:30:00"), PhaseLunch, false},
		{"closing auction", today + " 14:40:00", true, session("30", "BC1", today+" 14:30:00"), PhaseClosingAuction, true},
		{"halted", today + " 10:00:00", true, session("80", "CD1", today+" 09:50:00"), PhaseHalted, true},
		{"board closed after ATC", today + " 14:50:00", true, session("99", "AC2", today+" 14:45:00"), PhaseClosed, false},
		{"board closed event before 9h is still pre-open", today + " 08:50:00", true, session("99", "AX1", today+" 08:30:00"), PhasePreOpen, false},
		// DNSE's last event is from Friday: it says nothing about today.
		{"stale event, early morning", today + " 07:00:00", true, session("99", "AC2", "2026-12-11 14:45:00"), PhasePreOpen, false},
		{"stale event, evening", today + " 18:00:00", true, session("99", "AC2", "2026-12-11 14:45:00"), PhaseClosed, false},
		{"stale event inside the window is unknown", today + " 10:00:00", true, session("99", "AC2", "2026-12-11 14:45:00"), PhaseUnknown, false},
		{"no event at all", today + " 10:00:00", true, nil, PhaseUnknown, false},
		{"unknown session id", today + " 10:00:00", true, session("55", "XX1", today+" 09:30:00"), PhaseUnknown, false},
	}
	for _, c := range cases {
		got := PhaseOf(at(c.now), c.workingDay, c.s)
		if got != c.want || got.Trading() != c.trading {
			t.Errorf("%s: phase=%s trading=%v, want %s %v", c.name, got, got.Trading(), c.want, c.trading)
		}
	}
}

func TestInTradingWindow(t *testing.T) {
	for in, want := range map[string]bool{
		"2026-12-14 08:44:00": false, "2026-12-14 08:45:00": true, "2026-12-14 15:15:00": true,
		"2026-12-14 15:16:00": false, "2026-12-12 10:00:00": false, // Saturday
	} {
		if got := InTradingWindow(at(in)); got != want {
			t.Errorf("%s: got %v want %v", in, got, want)
		}
	}
}

func TestCloseBefore(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	daily := []Candle{{Time: day(9), Close: 47.4}, {Time: day(10), Close: 48.3}, {Time: day(11), Close: 47.6}}
	at := time.Date(2026, 12, 11, 7, 45, 0, 0, time.UTC) // 14:45 in Vietnam
	if got := CloseBefore(daily, at); got != 48.3 {
		t.Fatalf("previous close = %v", got)
	}
	if got := CloseBefore(daily[:2], at); got != 0 {
		t.Fatalf("a series that stops before the match date must be unknown, got %v", got)
	}
	if got := CloseBefore(daily[:1], day(9)); got != 0 {
		t.Fatalf("no earlier candle must be unknown, got %v", got)
	}
}
