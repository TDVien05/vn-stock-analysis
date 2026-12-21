package domain

import (
	"maps"
	"slices"
	"time"
)

// How VolumeRatio20 was measured.
const (
	VolumeFullDay  = "full_day"  // the last bar against the mean of 20 whole sessions
	VolumeSameTime = "same_time" // today so far against the same time of day in earlier sessions
)

const (
	intradayBar     = 15 * time.Minute
	pastSessions    = 20
	minPastSessions = 10
)

// BarPartial tells whether the last daily bar (dated bar, cached at fetched) may still be missing trades
// of its session. In progress is partial and closed or no new trades is final. For stale or unknown the
// cache time decides: a bar captured before 15:00 of its own day is partial, however long ago; with no
// cache time known, a bar dated today (Vietnam time, now) is treated as partial.
func BarPartial(state DataState, bar, fetched, now time.Time) bool {
	switch state {
	case DataInProgress:
		return true
	case DataClosed, DataNoNewTrades:
		return false
	}
	d := day(bar)
	if fetched.IsZero() {
		return d.Equal(day(now))
	}
	return fetched.Before(d.Add(sessionCloseHour * time.Hour))
}

// SameTimeVolume replaces the volume ratio with a fair one for a partial bar: the volume of today's
// completed 15-minute bars (bar start + 15 minutes <= the time intraday was cached) over the mean, across
// the previous 20 sessions, of their volume up to the same time of day. A slot with no trade counts as 0,
// and so does a whole session with no trade: sessions (the index's daily bar times, which exist for every
// real session) name those days, but only after the earliest intraday date, before which nothing is known.
// Without sessions only dates with an intraday bar count. Today is the date of the last daily bar. The
// ratio stays nil, never the full-day figure, when there are fewer than 10 earlier sessions, no bar
// today, a zero mean, or the cache is older than that day.
func (t *Technical) SameTimeVolume(intraday History, sessions []time.Time) {
	t.VolumeBasis, t.VolumeRatio20, t.VolumeAsOf = VolumeSameTime, nil, ""
	today := day(t.LastDate)
	var cut time.Duration // time of day up to which bars count
	switch f := day(intraday.FetchedAt); {
	case intraday.FetchedAt.IsZero() || f.Before(today):
		return
	case f.After(today):
		cut = 24 * time.Hour // cached after that day: the whole session is in
	default:
		cut = intraday.FetchedAt.Sub(today)
	}
	sums := map[string]int64{} // volume up to the cut, by Vietnam date
	for _, b := range intraday.Candles {
		d := day(b.Time)
		k := d.Format(dayLayout)
		sums[k] += 0 // a date with any bar is a session, even when no bar counts before the cut
		if b.Time.Sub(d)+intradayBar <= cut {
			sums[k] += b.Volume
		}
	}
	todayKey := today.Format(dayLayout)
	if len(sums) > 0 {
		first := slices.Min(slices.Collect(maps.Keys(sums))) // the earliest date may be cut short by the lookback
		for _, s := range sessions {
			if k := day(s).Format(dayLayout); k > first && k < todayKey {
				sums[k] += 0
			}
		}
	}
	soFar, ok := sums[todayKey]
	if !ok {
		return
	}
	delete(sums, todayKey)
	var past []string
	for k := range sums {
		if k < todayKey {
			past = append(past, k)
		}
	}
	slices.Sort(past)
	if len(past) > pastSessions {
		past = past[len(past)-pastSessions:]
	}
	if len(past) < minPastSessions {
		return
	}
	var total int64
	for _, k := range past {
		total += sums[k]
	}
	if total == 0 {
		return
	}
	t.VolumeRatio20 = ptr(float64(soFar) / (float64(total) / float64(len(past))))
	t.VolumeAsOf = today.Add(min(cut.Truncate(intradayBar), sessionCloseHour*time.Hour)).Format("15:04")
}
