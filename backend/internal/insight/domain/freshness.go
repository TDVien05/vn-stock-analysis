package domain

import (
	"slices"
	"time"
)

// DataState says whether the last daily bar is the final one of the latest session.
type DataState string

const (
	DataInProgress  DataState = "in_progress"   // the latest session is still going, the bar is partial
	DataClosed      DataState = "closed"        // the bar is the final one of the latest session
	DataStale       DataState = "stale"         // later sessions, or the rest of this one, are not in the cache yet
	DataNoNewTrades DataState = "no_new_trades" // the cache is current; the symbol had no matched trade since the bar
	DataUnknown     DataState = "unknown"       // the calendar cannot tell, so nothing is claimed
)

// History is the cached daily candles of a symbol and when the cache was filled.
type History struct {
	Candles   []Candle
	FetchedAt time.Time
}

// DataStatus is the state of the last bar and the latest session it is judged against ("YYYY-MM-DD", empty when unknown).
type DataStatus struct {
	State       DataState
	SessionDate string
}

// MarketClock is what the calendar knows, handed in by an adapter.
type MarketClock struct {
	Now           time.Time
	CalendarKnown bool // the working-day calendar was fetched from the exchange
	PhaseKnown    bool // the phase of today's session is known
	Started       bool // today is a working day and its session has begun (trading, lunch or closed)
	Trading       bool // orders may still match today (auctions, continuous, halt, lunch)
	// LastSession is the date of the newest cached VNINDEX daily bar: every working day has one, so it
	// names the last real session, holidays included. LastSessionFetched is when that cache was filled.
	LastSession        time.Time
	LastSessionFetched time.Time
}

var vnZone = time.FixedZone("ICT", 7*3600)

const (
	dayLayout        = "2006-01-02"
	sessionCloseHour = 15 // Vietnam time; a bar fetched after this holds the final session bar
	recentWindow     = 30 * time.Minute
	indexMaxAge      = 24 * time.Hour
)

// AssessData judges the last bar (its date) fetched at the given time. It never guesses: when the
// calendar cannot name the latest session it answers stale only if the bar is provably behind.
func AssessData(bar, fetched time.Time, c MarketClock) DataStatus {
	now := c.Now.In(vnZone)
	today := day(now)
	var e time.Time
	degraded := !c.CalendarKnown || !c.PhaseKnown
	if c.CalendarKnown && c.PhaseKnown && c.Started {
		e = today
	} else {
		if c.LastSession.IsZero() {
			return DataStatus{State: DataUnknown}
		}
		e = day(c.LastSession)
		if now.Sub(c.LastSessionFetched) > indexMaxAge {
			degraded = true
		}
	}

	known := !fetched.IsZero()
	captured := known && !fetched.Before(e.Add(sessionCloseHour*time.Hour))
	recent := known && e.Equal(today) && now.Sub(fetched) <= recentWindow
	barDay := day(bar)

	state := DataStale
	switch {
	case barDay.Before(e):
		if captured || recent {
			state = DataNoNewTrades
		}
	case captured && !(e.Equal(today) && c.Trading):
		state = DataClosed
	case recent:
		state = DataInProgress
	}
	if degraded && !(state == DataStale && barDay.Before(e)) {
		return DataStatus{State: DataUnknown}
	}
	return DataStatus{State: state, SessionDate: e.Format(dayLayout)}
}

// day is the Vietnam calendar date of t, as midnight Vietnam time.
func day(t time.Time) time.Time {
	y, m, d := t.In(vnZone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, vnZone)
}

// noLine names the facts that are nil when no valid trend line exists: that is a finding, not missing data.
var noLine = []string{"supportLine", "resistanceLine", "closeVsSupportPct", "closeVsResistancePct"}

// MissingIndicators names (as the facts do) the indicators that could not be computed.
func MissingIndicators(t *Technical) []string {
	out := []string{}
	for _, f := range Facts(t) {
		if f.Value == nil && !slices.Contains(noLine, f.Name) {
			out = append(out, f.Name)
		}
	}
	return out
}
