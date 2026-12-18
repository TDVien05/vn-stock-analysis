package domain

import (
	"testing"
	"time"
)

// bars builds n daily candles ending on the 20th-day-ago style dates: day i is 2026-11-01 + i.
func bars(n int, close float64, vol int64) []Candle {
	out := make([]Candle, n)
	for i := range out {
		out[i] = Candle{Time: time.Date(2026, 11, 1+i, 0, 0, 0, 0, VNZone), Close: close, Volume: vol}
	}
	return out
}

func TestSummarizeEOD(t *testing.T) {
	long := bars(25, 10, 1000) // 2026-11-01 .. 2026-11-25
	long[24].Close, long[24].Volume = 12, 2000
	withZero := append(bars(3, 10, 100), Candle{Time: time.Date(2026, 11, 4, 0, 0, 0, 0, VNZone), Close: 0, Volume: 5})
	for _, c := range []struct {
		name    string
		candles []Candle
		target  string
		want    EOD
	}{
		{"none", nil, "2026-11-25", EOD{Symbol: "X", ScannedFor: "2026-11-25"}},
		{"one bar", bars(1, 10, 100), "2026-11-25", EOD{Symbol: "X", Day: "2026-11-01", Close: 10, Volume: 100, ScannedFor: "2026-11-25"}},
		{"two bars", bars(2, 10, 100), "2026-11-25", EOD{Symbol: "X", Day: "2026-11-02", Close: 10, PrevClose: 10, Volume: 100, ScannedFor: "2026-11-25"}},
		{"19 bars: no average", bars(19, 10, 100), "2026-11-25", EOD{Symbol: "X", Day: "2026-11-19", Close: 10, PrevClose: 10, Volume: 100, ScannedFor: "2026-11-25"}},
		// last 20 bars: 19 x (10*1000*1000) + 12*2000*1000
		{"20+ bars", long, "2026-11-25", EOD{Symbol: "X", Day: "2026-11-25", Close: 12, PrevClose: 10, Volume: 2000, AvgValue20: (19*10e6 + 24e6) / 20, ScannedFor: "2026-11-25"}},
		{"bars after the target are ignored", bars(5, 10, 100), "2026-11-03", EOD{Symbol: "X", Day: "2026-11-03", Close: 10, PrevClose: 10, Volume: 100, ScannedFor: "2026-11-03"}},
		{"zero close ignored", withZero, "2026-11-25", EOD{Symbol: "X", Day: "2026-11-03", Close: 10, PrevClose: 10, Volume: 100, ScannedFor: "2026-11-25"}},
	} {
		if got := SummarizeEOD("X", c.target, c.candles); got != c.want {
			t.Errorf("%s: got %+v want %+v", c.name, got, c.want)
		}
	}
}

func TestEODAllowed(t *testing.T) {
	at := func(day, hm string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hm, VNZone)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct {
		name        string
		now         time.Time
		trading, wd bool
		want        bool
	}{
		{"trading", at("2026-12-17", "10:00"), true, true, false},
		{"working day 07:59", at("2026-12-17", "07:59"), false, true, true},
		{"working day 08:00", at("2026-12-17", "08:00"), false, true, false},
		{"working day lunch", at("2026-12-17", "12:00"), false, true, false},
		{"working day 15:29", at("2026-12-17", "15:29"), false, true, false},
		{"working day 15:30", at("2026-12-17", "15:30"), false, true, true},
		{"working day night", at("2026-12-17", "23:00"), false, true, true},
		{"saturday midday", at("2026-12-19", "10:00"), false, false, true},
		{"holiday midday", at("2026-12-17", "10:00"), false, false, true},
		{"trading beats non-working flag", at("2026-12-19", "10:00"), true, false, false},
	} {
		if got := EODAllowed(c.now, c.trading, c.wd); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
