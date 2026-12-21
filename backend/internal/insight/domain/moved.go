package domain

import "math"

// movedClosePct is how far the close may drift from the one a reading was written from before the reading
// counts as outdated, in percent.
const movedClosePct = 2

// Moved tells whether the numbers changed enough since a reading was written that the reading should be
// made again: the RSI crossed 30 or 70, the close crossed SMA20, SMA50 or SMA200, the close differs by
// more than 2%, or one of those indicators appeared or disappeared. Either side nil counts as moved.
func Moved(old, now *Technical) bool {
	if old == nil || now == nil {
		return true
	}
	if old.LastClose <= 0 || math.Abs(now.LastClose/old.LastClose-1)*100 > movedClosePct {
		return true
	}
	if (old.RSI14 == nil) != (now.RSI14 == nil) {
		return true
	}
	if old.RSI14 != nil && ((*old.RSI14 < rsiOversold) != (*now.RSI14 < rsiOversold) || (*old.RSI14 < rsiOverbought) != (*now.RSI14 < rsiOverbought)) {
		return true
	}
	for _, p := range [][2]*float64{{old.SMA20, now.SMA20}, {old.SMA50, now.SMA50}, {old.SMA200, now.SMA200}} {
		if (p[0] == nil) != (p[1] == nil) {
			return true
		}
		if p[0] != nil && (old.LastClose > *p[0]) != (now.LastClose > *p[1]) {
			return true
		}
	}
	return false
}
