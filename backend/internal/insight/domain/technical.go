// Package domain holds the insight feature's rules: technical indicators computed from daily candles,
// the investment styles a user can pick, and the guard that keeps advice out of AI answers.
package domain

import (
	"math"
	"time"
)

// Candle is one daily bar. Prices are in thousand VND, as DNSE reports them (54.5 means 54,500 VND).
type Candle struct {
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
}

// Technical is what the code computes from the candles. A nil field means there were not enough bars
// for it. Percentages are in percent (5 means 5%).
type Technical struct {
	Bars      int
	LastDate  time.Time
	LastClose float64 // thousand VND

	SMA20  *float64
	SMA50  *float64
	SMA200 *float64
	// Close relative to each average, in percent (positive means above).
	VsSMA20  *float64
	VsSMA50  *float64
	VsSMA200 *float64

	RSI14         *float64 // Wilder's RSI, 0 to 100
	MACD          *float64 // EMA12 - EMA26, thousand VND
	MACDSignal    *float64 // EMA9 of MACD
	MACDHistogram *float64 // MACD - signal
	ATR14Pct      *float64 // Wilder's average true range, as percent of the last close

	ADX14   *float64 // Wilder's trend strength, 0 to 100, whatever the direction
	PlusDI  *float64 // upward directional movement, 0 to 100
	MinusDI *float64 // downward directional movement, 0 to 100

	BBUpper        *float64 // Bollinger 20/2: SMA20 + 2 population standard deviations, thousand VND
	BBLower        *float64
	BBWidthPct     *float64 // band width as percent of SMA20
	BBWidthRank120 *float64 // percent of the 120 earlier widths that are narrower than the current one

	// OBV20Pct is the on-balance volume change of the last 20 bars as percent of the volume traded in them:
	// 100 means every share changed hands on a rising day. Uses closes only, so days locked at the ceiling
	// or floor (high = low) count in full, unlike money flow measures built on the daily range.
	OBV20Pct *float64
	// VolumeRatio20 is the last volume / average of the 20 bars before it (VolumeBasis full_day), or, while
	// the last bar is partial, today's volume so far / the same measure up to the same time of earlier
	// sessions (same_time, see SameTimeVolume). VolumeAsOf is that time of day (HH:mm, Vietnam time).
	VolumeRatio20 *float64
	VolumeBasis   string
	VolumeAsOf    string
	AvgVolume20   *float64 // shares

	// Highest high and lowest low of the last N bars (the last bar included), and the close relative
	// to them in percent: VsHigh is zero or negative, VsLow zero or positive.
	High20, Low20, VsHigh20, VsLow20 *float64
	High60, Low60, VsHigh60, VsLow60 *float64

	RangePos60 *float64 // close within the 60-bar range: 0 at the low, 100 at the high

	// Price change over the last N bars, in percent.
	Change20  *float64
	Change60  *float64
	Change120 *float64
	Change250 *float64

	// Largest fall of the close from its running peak, and the current fall from the highest close, over
	// all bars given, in percent (zero or negative).
	DrawdownMaxPct, DrawdownNowPct *float64
	// AvgValue20 is the mean trading value (volume x close) of the 20 bars before the last one, in
	// billion VND: an approximation, as the real matched value is not in the candles.
	AvgValue20 *float64

	// Trend lines through past lows and highs, valued at the last bar (thousand VND), and the close
	// relative to them in percent. nil means no valid line was found, not missing data.
	Support, Resistance, VsSupport, VsResistance *float64

	// Price change over n of the symbol's own bars minus VN-Index's change between the same two
	// dates, in percentage points (positive means it did better). Set by CompareIndex.
	VsIndex20, VsIndex60, VsIndex120, VsIndex250 *float64
}

func ptr(v float64) *float64 { return &v }

func pct(a, b float64) *float64 {
	if b == 0 {
		return nil
	}
	return ptr((a/b - 1) * 100)
}

// positive drops bars with a non-positive close: they are gaps, not prices.
func positive(candles []Candle) []Candle {
	bars := make([]Candle, 0, len(candles))
	for _, c := range candles {
		if c.Close > 0 {
			bars = append(bars, c)
		}
	}
	return bars
}

// ComputeTechnical computes the indicators from candles in time order (oldest first). It returns nil
// for an empty series.
func ComputeTechnical(candles []Candle) *Technical {
	bars := positive(candles)
	if len(bars) == 0 {
		return nil
	}
	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}
	last := bars[len(bars)-1]
	t := &Technical{Bars: len(bars), LastDate: last.Time, LastClose: last.Close, VolumeBasis: VolumeFullDay}

	t.SMA20, t.SMA50, t.SMA200 = sma(closes, 20), sma(closes, 50), sma(closes, 200)
	if t.SMA20 != nil {
		t.VsSMA20 = pct(last.Close, *t.SMA20)
	}
	if t.SMA50 != nil {
		t.VsSMA50 = pct(last.Close, *t.SMA50)
	}
	if t.SMA200 != nil {
		t.VsSMA200 = pct(last.Close, *t.SMA200)
	}
	t.RSI14 = rsi(closes, 14)
	t.MACD, t.MACDSignal, t.MACDHistogram = macd(closes)
	if a := atr(bars, 14); a != nil {
		t.ATR14Pct = ptr(*a / last.Close * 100)
	}
	t.ADX14, t.PlusDI, t.MinusDI = adx(bars, 14)
	t.BBUpper, t.BBLower, t.BBWidthPct, t.BBWidthRank120 = bollinger(closes, 20, 120)
	t.OBV20Pct = obvPct(bars, 20)
	t.AvgVolume20, t.VolumeRatio20 = volume(bars, 20)
	t.High20, t.Low20, t.VsHigh20, t.VsLow20 = band(bars, 20)
	t.High60, t.Low60, t.VsHigh60, t.VsLow60 = band(bars, 60)
	if t.High60 != nil && *t.High60 > *t.Low60 {
		t.RangePos60 = ptr((last.Close - *t.Low60) / (*t.High60 - *t.Low60) * 100)
	}
	t.Change20, t.Change60, t.Change120, t.Change250 = change(closes, 20), change(closes, 60), change(closes, 120), change(closes, 250)
	t.DrawdownMaxPct, t.DrawdownNowPct = drawdown(closes, 20)
	t.AvgValue20 = tradingValue(bars, 20)
	t.Support, t.Resistance = lineValues(bars)
	if t.Support != nil {
		t.VsSupport = pct(last.Close, *t.Support)
	}
	if t.Resistance != nil {
		t.VsResistance = pct(last.Close, *t.Resistance)
	}
	return t
}

// CompareIndex sets the VsIndex fields from the index's daily bars. Both ends are matched by calendar
// date; when the index has no bar on either date the field stays nil.
func (t *Technical) CompareIndex(candles, index []Candle) {
	bars := positive(candles)
	closeOn := map[string]float64{}
	for _, c := range positive(index) {
		closeOn[c.Time.Format(dayLayout)] = c.Close
	}
	for _, w := range []struct {
		n   int
		dst **float64
	}{{20, &t.VsIndex20}, {60, &t.VsIndex60}, {120, &t.VsIndex120}, {250, &t.VsIndex250}} {
		if len(bars) <= w.n {
			continue
		}
		a, b := bars[len(bars)-1-w.n], bars[len(bars)-1]
		ia, okA := closeOn[a.Time.Format(dayLayout)]
		ib, okB := closeOn[b.Time.Format(dayLayout)]
		if okA && okB {
			*w.dst = ptr((b.Close/a.Close-1)*100 - (ib/ia-1)*100)
		}
	}
}

// drawdown is the deepest close-to-peak fall and the last close against the highest close.
func drawdown(closes []float64, minBars int) (maxFall, now *float64) {
	if len(closes) < minBars {
		return nil, nil
	}
	peak, worst := closes[0], 0.0
	for _, c := range closes {
		peak = math.Max(peak, c)
		worst = math.Min(worst, (c/peak-1)*100)
	}
	return ptr(worst), pct(closes[len(closes)-1], peak)
}

// tradingValue is the mean of volume x close over the n bars before the last one, in billion VND
// (prices are in thousand VND).
func tradingValue(b []Candle, n int) *float64 {
	if len(b) < n+1 {
		return nil
	}
	s := 0.0
	for _, c := range b[len(b)-1-n : len(b)-1] {
		s += float64(c.Volume) * c.Close * 1000
	}
	return ptr(s / float64(n) / 1e9)
}

// lineValues is the support and resistance line at the last bar; nil for no valid line or a value that
// is not positive. Highs and lows fall back to the close as band does.
func lineValues(b []Candle) (support, resistance *float64) {
	high, low := make([]float64, len(b)), make([]float64, len(b))
	for i, c := range b {
		high[i], low[i] = c.High, c.Low
		if high[i] <= 0 {
			high[i] = c.Close
		}
		if low[i] <= 0 {
			low[i] = c.Close
		}
	}
	at := func(l *trendLine) *float64 {
		if l == nil {
			return nil
		}
		if v := l.at(len(b) - 1); v > 0 {
			return ptr(v)
		}
		return nil
	}
	s, r := trendlines(high, low)
	return at(s), at(r)
}

// sma is the mean of the last n values.
func sma(v []float64, n int) *float64 {
	if len(v) < n {
		return nil
	}
	s := 0.0
	for _, x := range v[len(v)-n:] {
		s += x
	}
	return ptr(s / float64(n))
}

// ema returns the exponential moving average series, seeded with the simple mean of the first n
// values. Index i of the result is the EMA at v[i+n-1].
func ema(v []float64, n int) []float64 {
	if len(v) < n {
		return nil
	}
	k := 2 / float64(n+1)
	out := make([]float64, 0, len(v)-n+1)
	seed := 0.0
	for _, x := range v[:n] {
		seed += x
	}
	e := seed / float64(n)
	out = append(out, e)
	for _, x := range v[n:] {
		e = x*k + e*(1-k)
		out = append(out, e)
	}
	return out
}

// rsi is Wilder's relative strength index over n periods (needs n+1 closes).
func rsi(v []float64, n int) *float64 {
	if len(v) < n+1 {
		return nil
	}
	var gain, loss float64
	for i := 1; i <= n; i++ {
		d := v[i] - v[i-1]
		if d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	gain, loss = gain/float64(n), loss/float64(n)
	for i := n + 1; i < len(v); i++ {
		d := v[i] - v[i-1]
		g, l := 0.0, 0.0
		if d > 0 {
			g = d
		} else {
			l = -d
		}
		gain = (gain*float64(n-1) + g) / float64(n)
		loss = (loss*float64(n-1) + l) / float64(n)
	}
	if loss == 0 {
		if gain == 0 {
			return ptr(50)
		}
		return ptr(100)
	}
	return ptr(100 - 100/(1+gain/loss))
}

// macd is the 12/26/9 MACD: needs 26+9-1 = 34 closes for the signal line.
func macd(v []float64) (line, signal, hist *float64) {
	e12, e26 := ema(v, 12), ema(v, 26)
	if e26 == nil {
		return nil, nil, nil
	}
	// Align: e26[i] is at v[i+25], e12[j] is at v[j+11], so j = i+14.
	m := make([]float64, len(e26))
	for i := range e26 {
		m[i] = e12[i+14] - e26[i]
	}
	line = ptr(m[len(m)-1])
	sig := ema(m, 9)
	if sig == nil {
		return line, nil, nil
	}
	signal = ptr(sig[len(sig)-1])
	hist = ptr(*line - *signal)
	return line, signal, hist
}

func trueRange(b []Candle, i int) float64 {
	h, l, pc := b[i].High, b[i].Low, b[i-1].Close
	return math.Max(h-l, math.Max(math.Abs(h-pc), math.Abs(l-pc)))
}

// adx is Wilder's average directional index with its two directional indicators. The directional
// indicators need n+1 bars, the index 2n.
func adx(b []Candle, n int) (index, plus, minus *float64) {
	if len(b) < n+1 {
		return nil, nil, nil
	}
	var tr, up, down, pdi, mdi, avg float64
	for i := 1; i < len(b); i++ {
		u, d := b[i].High-b[i-1].High, b[i-1].Low-b[i].Low
		if u <= d || u < 0 {
			u = 0
		}
		if d <= b[i].High-b[i-1].High || d < 0 {
			d = 0
		}
		if i > n { // Wilder's running sums
			tr, up, down = tr-tr/float64(n), up-up/float64(n), down-down/float64(n)
		}
		tr, up, down = tr+trueRange(b, i), up+u, down+d
		if i < n {
			continue
		}
		pdi, mdi = 0, 0
		if tr > 0 {
			pdi, mdi = up/tr*100, down/tr*100
		}
		dx := 0.0
		if pdi+mdi > 0 {
			dx = math.Abs(pdi-mdi) / (pdi + mdi) * 100
		}
		if i < 2*n {
			avg += dx / float64(n) // the first value is the mean of n readings
		} else {
			avg = (avg*float64(n-1) + dx) / float64(n)
		}
	}
	if len(b) >= 2*n {
		index = ptr(avg)
	}
	return index, ptr(pdi), ptr(mdi)
}

// bollinger is the n-bar band at 2 population standard deviations, its width in percent of the average,
// and how that width ranks against the `past` widths before it.
func bollinger(v []float64, n, past int) (upper, lower, width, rank *float64) {
	if len(v) < n {
		return nil, nil, nil, nil
	}
	at := func(end int) (mean, sd float64) {
		w := v[end-n : end]
		mean = *sma(w, n)
		for _, x := range w {
			sd += (x - mean) * (x - mean)
		}
		return mean, math.Sqrt(sd / float64(n))
	}
	mean, sd := at(len(v))
	cur := 4 * sd / mean * 100
	upper, lower, width = ptr(mean+2*sd), ptr(mean-2*sd), ptr(cur)
	if len(v) < n+past {
		return upper, lower, width, nil
	}
	narrower := 0
	for end := len(v) - past; end < len(v); end++ {
		if m, s := at(end); 4*s/m*100 < cur {
			narrower++
		}
	}
	return upper, lower, width, ptr(float64(narrower) / float64(past) * 100)
}

// obvPct is the change of on-balance volume over n bars relative to the volume traded in them.
func obvPct(b []Candle, n int) *float64 {
	if len(b) < n+1 {
		return nil
	}
	var net, total float64
	for i := len(b) - n; i < len(b); i++ {
		vol := float64(b[i].Volume)
		total += vol
		if b[i].Close > b[i-1].Close {
			net += vol
		} else if b[i].Close < b[i-1].Close {
			net -= vol
		}
	}
	if total == 0 {
		return nil
	}
	return ptr(net / total * 100)
}

// atr is Wilder's average true range over n periods (needs n+1 bars).
func atr(b []Candle, n int) *float64 {
	if len(b) < n+1 {
		return nil
	}
	a := 0.0
	for i := 1; i <= n; i++ {
		a += trueRange(b, i)
	}
	a /= float64(n)
	for i := n + 1; i < len(b); i++ {
		a = (a*float64(n-1) + trueRange(b, i)) / float64(n)
	}
	return ptr(a)
}

// volume is the average of the n bars before the last one, and the last volume relative to it.
func volume(b []Candle, n int) (avg, ratio *float64) {
	if len(b) < n+1 {
		return nil, nil
	}
	s := 0.0
	for _, c := range b[len(b)-1-n : len(b)-1] {
		s += float64(c.Volume)
	}
	a := s / float64(n)
	if a == 0 {
		return ptr(0), nil
	}
	return ptr(a), ptr(float64(b[len(b)-1].Volume) / a)
}

// band is the highest high and lowest low of the last n bars and the close relative to them.
func band(b []Candle, n int) (high, low, vsHigh, vsLow *float64) {
	if len(b) < n {
		return nil, nil, nil, nil
	}
	h, l := math.Inf(-1), math.Inf(1)
	for _, c := range b[len(b)-n:] {
		hi, lo := c.High, c.Low
		// Some bars carry no range; fall back to the close so they still count.
		if hi <= 0 {
			hi = c.Close
		}
		if lo <= 0 {
			lo = c.Close
		}
		h, l = math.Max(h, hi), math.Min(l, lo)
	}
	last := b[len(b)-1].Close
	return ptr(h), ptr(l), pct(last, h), pct(last, l)
}

// change is the percent change of the last close against the close n bars earlier.
func change(v []float64, n int) *float64 {
	if len(v) < n+1 {
		return nil
	}
	return pct(v[len(v)-1], v[len(v)-1-n])
}
