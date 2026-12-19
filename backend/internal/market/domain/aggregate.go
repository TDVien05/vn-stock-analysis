package domain

import (
	"slices"
	"time"
)

const dayLayout = "2006-01-02"

// Aggregate builds "1M" or "1Y" candles (Vietnam time) from finer bars, daily or monthly. The input may be
// unsorted; of several bars on the same Vietnam day the last one wins. A candle's Time is the time of the
// first bar in its bucket. Any other resolution returns nil.
func Aggregate(in []Candle, res string) []Candle {
	keyLen := map[string]int{"1M": 7, "1Y": 4}[res] // prefix of "2006-01-02"
	if keyLen == 0 {
		return nil
	}
	bars := slices.Clone(in)
	slices.SortStableFunc(bars, func(a, b Candle) int { return a.Time.Compare(b.Time) })
	var days []Candle // one bar per day
	for _, c := range bars {
		if n := len(days); n > 0 && sameDay(days[n-1].Time, c.Time) {
			days[n-1] = c
		} else {
			days = append(days, c)
		}
	}
	var out []Candle
	for _, c := range days {
		if n := len(out); n > 0 && bucket(out[n-1].Time, keyLen) == bucket(c.Time, keyLen) {
			o := &out[n-1]
			o.High, o.Low, o.Close, o.Volume = max(o.High, c.High), min(o.Low, c.Low), c.Close, o.Volume+c.Volume
		} else {
			out = append(out, c)
		}
	}
	return out
}

func sameDay(a, b time.Time) bool { return bucket(a, 10) == bucket(b, 10) }

func bucket(t time.Time, n int) string { return t.In(VNZone).Format(dayLayout)[:n] }

// MonthKey is the Vietnam-time "YYYY-MM" of t.
func MonthKey(t time.Time) string { return bucket(t, 7) }
