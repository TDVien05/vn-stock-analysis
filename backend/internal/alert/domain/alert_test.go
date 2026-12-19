package domain

import (
	"math"
	"testing"
	"time"
)

func at(day, clock string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+clock, Zone)
	if err != nil {
		panic(err)
	}
	return t
}

func TestHitPrice(t *testing.T) {
	armedMorning := at("2026-12-17", "09:30")
	armedEvening := at("2026-12-16", "20:00")
	for _, c := range []struct {
		name  string
		kind  Kind
		th    float64
		armed time.Time
		q     Quote
		want  float64
		hit   bool
	}{
		{"above hit at threshold", PriceAbove, 100, armedMorning, Quote{Last: 100, Time: at("2026-12-17", "10:00")}, 100, true},
		{"above below threshold", PriceAbove, 100, armedMorning, Quote{Last: 99.9, High: 101, Time: at("2026-12-17", "10:00")}, 0, false},
		{"below hit", PriceBelow, 50, armedMorning, Quote{Last: 49.5, Time: at("2026-12-17", "10:00")}, 49.5, true},
		{"below not hit", PriceBelow, 50, armedMorning, Quote{Last: 50.5, Time: at("2026-12-17", "10:00")}, 0, false},
		{"same day uses last, not the high", PriceAbove, 100, armedMorning, Quote{Last: 99, High: 105, Time: at("2026-12-17", "10:00")}, 0, false},
		{"armed before today uses the high", PriceAbove, 100, armedEvening, Quote{Last: 99, High: 105, Time: at("2026-12-17", "10:00")}, 105, true},
		{"armed before today uses the low", PriceBelow, 50, armedEvening, Quote{Last: 52, Low: 48, Time: at("2026-12-17", "10:00")}, 48, true},
		{"armed before today, no low known", PriceBelow, 50, armedEvening, Quote{Last: 52, Time: at("2026-12-17", "10:00")}, 0, false},
		{"old close does not fire", PriceAbove, 100, at("2026-12-17", "20:00"), Quote{Last: 110, High: 110, Time: at("2026-12-17", "14:45")}, 0, false},
		{"data exactly at armed_at is old", PriceAbove, 100, armedMorning, Quote{Last: 110, Time: armedMorning}, 0, false},
		{"no price", PriceAbove, 100, armedMorning, Quote{Time: at("2026-12-17", "10:00")}, 0, false},
		{"tolerance", PriceAbove, 100.1, armedMorning, Quote{Last: 100.1 - 1e-10, Time: at("2026-12-17", "10:00")}, 100.1 - 1e-10, true},
		{"wrong kind", VolumeSpike, 2, armedMorning, Quote{Last: 100, Time: at("2026-12-17", "10:00")}, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := Alert{Kind: c.kind, Threshold: c.th, ArmedAt: c.armed}
			got, ok := a.HitPrice(c.q)
			if ok != c.hit || (ok && got != c.want) {
				t.Fatalf("got %v %v, want %v %v", got, ok, c.want, c.hit)
			}
		})
	}
}

// bars returns n daily bars of the same volume ending the day before `last`.
func bars(n int, vol int64, last string) []DayVolume {
	end, _ := time.ParseInLocation("2006-01-02", last, Zone)
	out := make([]DayVolume, n)
	for i := range out {
		out[i] = DayVolume{Day: end.AddDate(0, 0, i-n+1).Format("2006-01-02"), Volume: vol}
	}
	return out
}

func TestHitVolume(t *testing.T) {
	armed := at("2026-12-16", "20:00")
	q := func(v int64) Quote { return Quote{Last: 100, Volume: v, Time: at("2026-12-17", "10:00")} }
	withToday := append(bars(20, 1000, "2026-12-16"), DayVolume{Day: "2026-12-17", Volume: 999999})
	for _, c := range []struct {
		name string
		th   float64
		bars []DayVolume
		q    Quote
		want float64
		hit  bool
	}{
		{"hit", 2, bars(20, 1000, "2026-12-16"), q(2000), 2, true},
		{"below multiplier", 2, bars(20, 1000, "2026-12-16"), q(1999), 0, false},
		{"today's partial bar is not in the average", 2, withToday, q(2000), 2, true},
		{"uses only the last 20 bars", 2, append(bars(5, 100000, "2026-12-01"), bars(20, 1000, "2026-12-16")...), q(2000), 2, true},
		{"19 bars is not enough", 2, bars(19, 1000, "2026-12-16"), q(5000), 0, false},
		{"zero average", 2, bars(20, 0, "2026-12-16"), q(5000), 0, false},
		{"old data", 2, bars(20, 1000, "2026-12-16"), Quote{Volume: 9000, Time: armed}, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := Alert{Kind: VolumeSpike, Threshold: c.th, ArmedAt: armed}
			got, ok := a.HitVolume(c.q, c.bars)
			if ok != c.hit || (ok && math.Abs(got-c.want) > 1e-9) {
				t.Fatalf("got %v %v, want %v %v", got, ok, c.want, c.hit)
			}
		})
	}
	if _, ok := (Alert{Kind: PriceAbove}).HitVolume(q(9000), bars(20, 1, "2026-12-16")); ok {
		t.Fatal("price alert must not hit on volume")
	}
}

func TestNormalizeThreshold(t *testing.T) {
	for _, c := range []struct {
		kind Kind
		in   float64
		want float64
		ok   bool
	}{
		{PriceAbove, 100.456, 100.46, true},
		{PriceBelow, 0.01, 0.01, true},
		{PriceAbove, 0.004, 0, false},
		{PriceAbove, 0, 0, false},
		{PriceAbove, -1, 0, false},
		{PriceAbove, 100000, 100000, true},
		{PriceAbove, 100001, 0, false},
		{PriceAbove, math.NaN(), 0, false},
		{PriceBelow, math.Inf(1), 0, false},
		{VolumeSpike, 1.4, 0, false},
		{VolumeSpike, 1.5, 1.5, true},
		{VolumeSpike, 20, 20, true},
		{VolumeSpike, 20.01, 0, false},
		{News, 123, 0, true},
		{Kind("x"), 1, 0, false},
	} {
		got, err := NormalizeThreshold(c.kind, c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("%s %v: got %v, %v", c.kind, c.in, got, err)
		}
	}
}

func TestNormalizeSymbol(t *testing.T) {
	if s, err := NormalizeSymbol(" fpt "); err != nil || s != "FPT" {
		t.Fatalf("%q %v", s, err)
	}
	for _, bad := range []string{"", "F P", "FPT!", "ABCDEFGHIJKLMNOPQRSTU"} {
		if _, err := NormalizeSymbol(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
