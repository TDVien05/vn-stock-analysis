package domain

import "math"

// trendlines ports trendlines() of frontend/src/shared/components/charts/indicators.ts. The two must give
// the same lines: change them together, or the chart and the facts will disagree.
const (
	trendWing      = 3
	trendLookback  = 120
	trendMaxSwings = 8
	trendTol       = 0.003
)

type trendLine struct {
	i1, i2  int
	p1, p2  float64
	touches int
}

// at is trendAt of the TypeScript file: the line's price at bar i, also past its anchors.
func (l trendLine) at(i int) float64 {
	return l.p1 + ((l.p2-l.p1)*float64(i-l.i1))/float64(l.i2-l.i1)
}

// trendlines returns the best support line (through swing lows) and resistance line (through swing
// highs), each nil when no line is valid.
func trendlines(high, low []float64) (support, resistance *trendLine) {
	return bestLine(high, low, true), bestLine(high, low, false)
}

func bestLine(high, low []float64, sup bool) *trendLine {
	n := len(high)
	val := func(i int) float64 {
		if sup {
			return low[i]
		}
		return high[i]
	}
	var swings []int
	for i := max(trendWing, n-trendLookback); i < n-trendWing; i++ {
		ok := true
		for k := i - trendWing; k <= i+trendWing && ok; k++ {
			ok = sup && val(k) >= val(i) || !sup && val(k) <= val(i)
		}
		if ok {
			swings = append(swings, i)
		}
	}
	if len(swings) > trendMaxSwings {
		swings = swings[len(swings)-trendMaxSwings:]
	}
	var best *trendLine
	for x := 0; x < len(swings); x++ {
		for y := x + 1; y < len(swings); y++ {
			i1, i2 := swings[x], swings[y]
			if i2-i1 < trendWing*2 {
				continue
			}
			line := trendLine{i1: i1, p1: val(i1), i2: i2, p2: val(i2)}
			ok := true
			for k := i1; k < n && ok; k++ {
				p := line.at(k)
				if sup {
					ok = low[k] >= p*(1-trendTol)
				} else {
					ok = high[k] <= p*(1+trendTol)
				}
			}
			if !ok {
				continue
			}
			for _, i := range swings {
				if p := line.at(i); i >= i1 && math.Abs(val(i)-p) <= p*trendTol {
					line.touches++
				}
			}
			if best == nil || line.touches > best.touches || line.touches == best.touches && i2 >= best.i2 {
				l := line
				best = &l
			}
		}
	}
	return best
}
