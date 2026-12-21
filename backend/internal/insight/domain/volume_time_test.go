package domain

import (
	"testing"
	"time"
)

func at(day, h, m int) time.Time { return time.Date(2026, 3, day, h, m, 0, 0, vnZone) }

// session is one day of 15-minute bars from 09:00 to 15:00 (24 bars), v shares each.
func session(day int, v int64, from, to int) []Candle {
	var out []Candle
	for s := from; s < to; s++ {
		out = append(out, Candle{Time: at(day, 9, 0).Add(time.Duration(s) * 15 * time.Minute), Volume: v})
	}
	return out
}

func intradayOf(days int, v int64) []Candle {
	var out []Candle
	for d := 1; d <= days; d++ {
		out = append(out, session(d, v, 0, 24)...)
	}
	return out
}

func partialTech(day int) *Technical {
	return &Technical{LastDate: at(day, 0, 0), VolumeBasis: VolumeFullDay, VolumeRatio20: ptr(0.1)}
}

func TestSameTimeVolumeAgainstTheSameTimeOfEarlierSessions(t *testing.T) {
	// 12 earlier sessions of 24 bars with 100 each; today has 8 bars of 300 up to 11:00 (bars 09:00..10:45).
	bars := intradayOf(12, 100)
	bars = append(bars, session(13, 300, 0, 8)...)
	tech := partialTech(13)
	tech.SameTimeVolume(History{Candles: bars, FetchedAt: at(13, 11, 2)}, nil)
	// Completed by 11:02: 8 bars today = 2400; earlier sessions up to 11:02 = 8 bars x 100 = 800 each.
	near(t, "ratio", tech.VolumeRatio20, 3)
	if tech.VolumeBasis != VolumeSameTime || tech.VolumeAsOf != "11:00" {
		t.Fatalf("%q %q", tech.VolumeBasis, tech.VolumeAsOf)
	}
	// A bar that has not finished is left out: at 10:59 the 10:45 bar is still going.
	tech = partialTech(13)
	tech.SameTimeVolume(History{Candles: bars, FetchedAt: at(13, 10, 59)}, nil)
	near(t, "ratio without the unfinished bar", tech.VolumeRatio20, 7*300.0/(7*100))
	if tech.VolumeAsOf != "10:45" {
		t.Fatalf("as of %q", tech.VolumeAsOf)
	}
}

func TestSameTimeVolumeCountsMissingSlotsAsZero(t *testing.T) {
	var bars []Candle
	for d := 1; d <= 12; d++ { // earlier sessions trade only in 4 of the first 8 slots
		for s := 0; s < 8; s += 2 {
			bars = append(bars, session(d, 100, s, s+1)...)
		}
	}
	bars = append(bars, session(13, 100, 0, 2)...)
	tech := partialTech(13)
	tech.SameTimeVolume(History{Candles: bars, FetchedAt: at(13, 11, 0)}, nil)
	near(t, "ratio", tech.VolumeRatio20, 200.0/400)
}

func TestSameTimeVolumeNeedsEnoughHistory(t *testing.T) {
	cases := map[string]History{
		"nine earlier sessions": {Candles: append(intradayOf(9, 100), session(13, 100, 0, 8)...), FetchedAt: at(13, 11, 0)},
		"before 09:15":          {Candles: append(intradayOf(12, 100), session(13, 100, 0, 1)...), FetchedAt: at(13, 9, 10)},
		"no bar today":          {Candles: intradayOf(12, 100), FetchedAt: at(13, 11, 0)},
		"earlier days are zero": {Candles: append(intradayOf(12, 0), session(13, 100, 0, 8)...), FetchedAt: at(13, 11, 0)},
		"cached before today":   {Candles: append(intradayOf(12, 100), session(13, 100, 0, 8)...), FetchedAt: at(12, 15, 0)},
		"nothing cached":        {},
	}
	for name, h := range cases {
		tech := partialTech(13)
		tech.SameTimeVolume(h, nil)
		if tech.VolumeRatio20 != nil || tech.VolumeBasis != VolumeSameTime || tech.VolumeAsOf != "" {
			t.Errorf("%s: ratio %v basis %s asOf %q (never the full-day figure)", name, tech.VolumeRatio20, tech.VolumeBasis, tech.VolumeAsOf)
		}
	}
}

func TestSameTimeVolumeUsesOnlyTheLatestTwentySessions(t *testing.T) {
	var bars []Candle
	for d := 1; d <= 25; d++ { // days 1-5 are huge and must fall outside the 20
		v := int64(100)
		if d <= 5 {
			v = 100000
		}
		bars = append(bars, session(d, v, 0, 24)...)
	}
	bars = append(bars, session(26, 100, 0, 8)...)
	tech := partialTech(26)
	tech.SameTimeVolume(History{Candles: bars, FetchedAt: at(26, 11, 0)}, nil)
	near(t, "ratio", tech.VolumeRatio20, 1)
}

func TestBarPartial(t *testing.T) {
	now := at(13, 11, 0)
	bar := at(13, 0, 0)
	cases := []struct {
		name    string
		state   DataState
		bar     time.Time
		fetched time.Time
		want    bool
	}{
		{"in progress", DataInProgress, bar, at(13, 15, 30), true},
		{"closed", DataClosed, bar, at(13, 10, 0), false},
		{"no new trades", DataNoNewTrades, at(12, 0, 0), at(13, 10, 0), false},
		{"unknown, today, no cache time", DataUnknown, bar, time.Time{}, true},
		{"unknown, past day, no cache time", DataUnknown, at(12, 0, 0), time.Time{}, false},
		{"stale, cached before that day's close", DataStale, at(12, 0, 0), at(12, 14, 0), true},
		{"stale, cached after that day's close", DataStale, at(12, 0, 0), at(12, 15, 5), false},
		{"unknown, cached before today's close", DataUnknown, bar, at(13, 10, 0), true},
		{"unknown, cached after today's close", DataUnknown, bar, at(13, 16, 0), false},
	}
	for _, tc := range cases {
		if got := BarPartial(tc.state, tc.bar, tc.fetched, now); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSameTimeVolumeCountsNoTradeSessionsFromTheIndexAsZero(t *testing.T) {
	var sessions []time.Time
	var candles []Candle
	for d := 1; d <= 12; d++ {
		sessions = append(sessions, at(d, 0, 0))
		if d == 5 || d == 9 { // the stock did not trade at all on these sessions
			continue
		}
		candles = append(candles, session(d, 100, 0, 8)...)
	}
	candles = append(candles, session(13, 100, 0, 8)...)
	tech := partialTech(13)
	tech.SameTimeVolume(History{Candles: candles, FetchedAt: at(13, 11, 0)}, sessions)
	// 10 trading sessions x 800 over 12 sessions; today 800.
	near(t, "ratio", tech.VolumeRatio20, 800/(8000.0/12))
	tech = partialTech(13)
	tech.SameTimeVolume(History{Candles: candles, FetchedAt: at(13, 11, 0)}, nil)
	near(t, "ratio without the index", tech.VolumeRatio20, 1)
}

func TestSameTimeVolumeIgnoresIndexSessionsBeforeTheEarliestIntradayDate(t *testing.T) {
	var sessions []time.Time
	for d := 1; d <= 12; d++ {
		sessions = append(sessions, at(d, 0, 0))
	}
	candles := session(8, 100, 0, 8) // intraday starts on day 8: days 1-7 have no data, not zero volume
	for d := 9; d <= 12; d++ {
		candles = append(candles, session(d, 100, 0, 8)...)
	}
	candles = append(candles, session(13, 100, 0, 8)...)
	tech := partialTech(13)
	tech.SameTimeVolume(History{Candles: candles, FetchedAt: at(13, 11, 0)}, sessions)
	if tech.VolumeRatio20 != nil { // only 5 usable sessions (8..12), fewer than 10
		t.Fatalf("ratio %v, want nil", *tech.VolumeRatio20)
	}
}
