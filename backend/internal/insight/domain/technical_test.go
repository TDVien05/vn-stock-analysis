package domain

import (
	"math"
	"testing"
	"time"
)

func near(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s: nil, want %v", name, want)
	}
	if math.Abs(*got-want) > 1e-6 {
		t.Fatalf("%s: %v, want %v", name, *got, want)
	}
}

func series(closes ...float64) []Candle {
	out := make([]Candle, len(closes))
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, c := range closes {
		out[i] = Candle{Time: day.AddDate(0, 0, i), Open: c, High: c + 1, Low: c - 1, Close: c, Volume: 1000}
	}
	return out
}

func rising(n int) []Candle {
	c := make([]float64, n)
	for i := range c {
		c[i] = float64(i + 1)
	}
	return series(c...)
}

func TestTechnicalNeedsEnoughBarsForEachIndicator(t *testing.T) {
	if ComputeTechnical(nil) != nil {
		t.Fatal("no bars, no reading")
	}
	tc := ComputeTechnical(rising(19))
	if tc.Bars != 19 || tc.LastClose != 19 || tc.SMA20 != nil || tc.RSI14 == nil || tc.MACD != nil || tc.Change20 != nil {
		t.Fatalf("19 bars: %+v", tc)
	}
	tc = ComputeTechnical(rising(33))
	if tc.MACD == nil || tc.MACDSignal != nil {
		t.Fatal("33 bars: the MACD line exists, its 9-bar signal does not yet")
	}
	tc = ComputeTechnical(rising(34))
	if tc.MACDSignal == nil || tc.MACDHistogram == nil {
		t.Fatal("34 bars: the signal line exists")
	}
	if ComputeTechnical(rising(199)).SMA200 != nil || ComputeTechnical(rising(200)).SMA200 == nil {
		t.Fatal("SMA200 needs exactly 200 bars")
	}
}

func TestTechnicalValuesOnAKnownSeries(t *testing.T) {
	tc := ComputeTechnical(rising(60)) // closes 1..60, high = close+1, low = close-1
	near(t, "sma20", tc.SMA20, 50.5)   // mean of 41..60
	near(t, "sma50", tc.SMA50, 35.5)   // mean of 11..60
	near(t, "vsSma20", tc.VsSMA20, (60/50.5-1)*100)
	near(t, "rsi", tc.RSI14, 100) // only gains
	near(t, "high20", tc.High20, 61)
	near(t, "low20", tc.Low20, 40)
	near(t, "vsHigh20", tc.VsHigh20, (60.0/61-1)*100)
	// The first bar's low is 0, which is no price: the band falls back to that bar's close.
	near(t, "low60", tc.Low60, 1)
	near(t, "vsLow60", tc.VsLow60, 5900)
	near(t, "change20", tc.Change20, (60.0/40-1)*100)
	near(t, "atr", tc.ATR14Pct, 2.0/60*100) // every true range is 2
	near(t, "volumeRatio", tc.VolumeRatio20, 1)
	// On a straight line both EMAs lag by a constant, so MACD is the constant gap and the histogram 0.
	near(t, "macd", tc.MACD, 7)
	near(t, "macdHist", tc.MACDHistogram, 0)
}

func TestRSIWilderSmoothing(t *testing.T) {
	// 14 alternating moves of +1/-1 then one +2: first averages are 7/14 each, then
	// gain = (0.5*13+2)/14, loss = (0.5*13)/14.
	closes := []float64{10}
	for i := 0; i < 14; i++ {
		if i%2 == 0 {
			closes = append(closes, closes[len(closes)-1]+1)
		} else {
			closes = append(closes, closes[len(closes)-1]-1)
		}
	}
	closes = append(closes, closes[len(closes)-1]+2)
	g, l := (0.5*13+2)/14, (0.5*13)/14
	near(t, "rsi", ComputeTechnical(series(closes...)).RSI14, 100-100/(1+g/l))

	flat := ComputeTechnical(series(5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5))
	near(t, "flat rsi", flat.RSI14, 50)
}

func TestTechnicalDropsGapsAndReadsVolumeSpikes(t *testing.T) {
	c := series(make([]float64, 21)...)
	for i := range c {
		c[i].Close, c[i].Volume = 10, 100
	}
	c[20].Volume = 250
	c = append(c[:10], append([]Candle{{Close: 0}}, c[10:]...)...) // a gap bar
	tc := ComputeTechnical(c)
	if tc.Bars != 21 {
		t.Fatalf("the gap bar must be dropped: %d", tc.Bars)
	}
	near(t, "avgVolume", tc.AvgVolume20, 100)
	near(t, "volumeRatio", tc.VolumeRatio20, 2.5)
}

func TestADXAndBollingerAndNetVolume(t *testing.T) {
	// Every bar: true range 2, upward move 1, downward move 0.
	tc := ComputeTechnical(rising(60))
	near(t, "+DI", tc.PlusDI, 50)
	near(t, "-DI", tc.MinusDI, 0)
	near(t, "adx", tc.ADX14, 100)
	if x := ComputeTechnical(rising(27)); x.ADX14 != nil || x.PlusDI == nil {
		t.Fatal("ADX needs 28 bars, the directional indicators 15")
	}
	// 41..60: population variance (20²-1)/12.
	sd := math.Sqrt(399.0 / 12)
	near(t, "upper", tc.BBUpper, 50.5+2*sd)
	near(t, "lower", tc.BBLower, 50.5-2*sd)
	near(t, "width", tc.BBWidthPct, 4*sd/50.5*100)
	// Constant spread over a rising average: the latest width is the narrowest of all.
	near(t, "rank", ComputeTechnical(rising(140)).BBWidthRank120, 0)
	if ComputeTechnical(rising(139)).BBWidthRank120 != nil {
		t.Fatal("the rank needs 120 earlier widths")
	}
	near(t, "rangePos60", tc.RangePos60, (60.0-1)/(61-1)*100)

	c := series(make([]float64, 21)...)
	for i := range c {
		c[i].Close, c[i].Volume = 10+float64(i%2), 100 // 10 up days, 10 down days
	}
	c[20].Volume = 300 // a down day
	near(t, "net volume", ComputeTechnical(c).OBV20Pct, (1000.0-1200)/2200*100)
}

func TestDrawdownAndTradingValueByHand(t *testing.T) {
	// Peak 20 at bar 10, then 10 for a while, then 18: max fall -50%, now -10%.
	closes := make([]float64, 21)
	for i := range closes {
		closes[i] = 10
	}
	closes[10], closes[20] = 20, 18
	tc := series(closes...)
	for i := range tc {
		tc[i].Volume = 2_000_000
	}
	tc[20].Volume = 99_000_000 // the last bar is not part of the average
	tech := ComputeTechnical(tc)
	near(t, "max drawdown", tech.DrawdownMaxPct, -50)
	near(t, "drawdown now", tech.DrawdownNowPct, -10)
	// 20 bars before the last: 19 at close 10 and one at close 20, 2e6 shares, prices in thousand VND.
	near(t, "avg value", tech.AvgValue20, (19*10+20)*2e6*1000/20/1e9)

	if few := ComputeTechnical(series(make([]float64, 19)...)); few != nil {
		t.Fatal("zero closes are gaps")
	}
	if few := ComputeTechnical(rising(19)); few.DrawdownMaxPct != nil || few.AvgValue20 != nil {
		t.Fatal("under 20 bars: no drawdown")
	}
}

func TestCompareIndexMatchesDatesAndSkipsMissingOnes(t *testing.T) {
	sym := make([]float64, 21)
	idx := make([]float64, 21)
	for i := range sym {
		sym[i], idx[i] = 100, 1000
	}
	sym[20], idx[20] = 110, 1020 // +10% against +2%
	tech := ComputeTechnical(series(sym...))
	tech.CompareIndex(series(sym...), series(idx...))
	near(t, "vsIndex20", tech.VsIndex20, 8)
	if tech.VsIndex60 != nil {
		t.Fatal("60 bars needed")
	}

	// The index has no bar on the symbol's start date.
	tech = ComputeTechnical(series(sym...))
	tech.CompareIndex(series(sym...), series(idx...)[1:])
	if tech.VsIndex20 != nil {
		t.Fatalf("missing date: %v", *tech.VsIndex20)
	}
}
