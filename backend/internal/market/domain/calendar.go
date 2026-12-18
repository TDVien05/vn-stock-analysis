package domain

import "time"

// VNZone is exchange time (UTC+7, no DST). A fixed offset so the binary needs no tzdata.
var VNZone = time.FixedZone("ICT", 7*3600)

// Trading session ids and events, from the DNSE spec (GET /market/trading-session).
const (
	SessionOpeningAuction = "10" // ATO
	SessionClosingAuction = "30" // ATC
	SessionContinuous     = "40"
	SessionHalt           = "80" // PCA, halted
	SessionBoardClosed    = "99"
	EventLunchBreak       = "AW8" // "Nghỉ trưa"
)

// TradingSession is the latest state change of one board (e.g. STO / G1 = HOSE round lots).
type TradingSession struct {
	MarketID    string
	BoardID     string
	ProdGroupID string
	SessionID   string
	EventID     string
	Time        time.Time // when DNSE recorded the event
}

// Phase is where the market is right now.
type Phase string

const (
	PhaseUnknown        Phase = "unknown" // no session event today and outside the rough window
	PhaseNonWorking     Phase = "non_working"
	PhasePreOpen        Phase = "pre_open"
	PhaseOpeningAuction Phase = "opening_auction"
	PhaseContinuous     Phase = "continuous"
	PhaseLunch          Phase = "lunch"
	PhaseClosingAuction Phase = "closing_auction"
	PhaseHalted         Phase = "halted"
	PhaseClosed         Phase = "closed"
)

// Trading reports whether orders are being matched (auctions and halts count: the board is live).
func (p Phase) Trading() bool {
	switch p {
	case PhaseOpeningAuction, PhaseContinuous, PhaseClosingAuction, PhaseHalted:
		return true
	}
	return false
}

// CalendarSnapshot is what the worker hands to the API: upcoming working dates and the latest session.
type CalendarSnapshot struct {
	WorkingDates []string // "YYYY-MM-DD"
	Session      *TradingSession
	FetchedAt    time.Time
}

// MarketStatus is the answer the API gives about "is the market open".
type MarketStatus struct {
	Open            bool
	Phase           Phase
	WorkingDay      bool
	NextWorkingDate string // first working date after today, "YYYY-MM-DD"
	SessionTime     *time.Time
	FetchedAt       time.Time
}

// InTradingWindow is the rough Mon-Fri 08:45-15:15 guess, used only when DNSE has told us nothing today.
func InTradingWindow(t time.Time) bool {
	t = t.In(VNZone)
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	return m >= 8*60+45 && m <= 15*60+15
}

// PhaseOf works out the phase from the working-day flag and the latest session event.
// An event from an earlier day says nothing about today, so it is ignored.
func PhaseOf(now time.Time, workingDay bool, s *TradingSession) Phase {
	if !workingDay {
		return PhaseNonWorking
	}
	n := now.In(VNZone)
	if s == nil || s.Time.In(VNZone).Format("2006-01-02") != n.Format("2006-01-02") {
		switch m := n.Hour()*60 + n.Minute(); {
		case m < 8*60+45:
			return PhasePreOpen
		case m > 15*60+15:
			return PhaseClosed
		}
		return PhaseUnknown
	}
	if s.EventID == EventLunchBreak {
		return PhaseLunch
	}
	switch s.SessionID {
	case SessionOpeningAuction:
		return PhaseOpeningAuction
	case SessionClosingAuction:
		return PhaseClosingAuction
	case SessionContinuous:
		return PhaseContinuous
	case SessionHalt:
		return PhaseHalted
	case SessionBoardClosed:
		if n.Hour() < 9 {
			return PhasePreOpen // the board has not opened yet today
		}
		return PhaseClosed
	}
	return PhaseUnknown
}
