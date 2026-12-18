package domain

// Bias is the reference reading of one group of indicators (BUSINESS.md section 4). It describes past
// prices; it is not a buy or sell signal.
type Bias string

const (
	BiasPositive Bias = "positive"
	BiasNeutral  Bias = "neutral"
	BiasNegative Bias = "negative"
)

// Signal is the reading of one group with the rule that decided it. An empty Bias means there are too few
// bars, or that the group has no direction (volatility).
type Signal struct {
	Group string
	Bias  Bias
	Code  string // names the rule; the client explains it with the numbers
}

// CodeNoData is the code of a group whose indicators could not be computed.
const CodeNoData = "no_data"

// Textbook thresholds, not tuned on our data: one year of a few symbols is too little to fit them.
const (
	adxTrending   = 20
	rsiOverbought = 70
	rsiOversold   = 30
	obvFlow       = 10 // net volume of 20 bars, percent of the volume traded
	rangeEdge     = 20 // outer fifth of the 60-bar range, percent
	squeezeRank   = 20
	expandedRank  = 80
)

// Assess reads each group by fixed rules, so the same numbers always give the same reading. Each group
// answers a different question; there is no combined score, because nothing here justifies the weights.
func Assess(t *Technical) []Signal {
	return []Signal{trendSignal(t), momentumSignal(t), volumeSignal(t), rangeSignal(t), volatilitySignal(t)}
}

// trendSignal: the close and the averages must line up, and ADX must say there is a trend at all.
func trendSignal(t *Technical) Signal {
	const g = "trend"
	if t.SMA20 == nil || t.SMA50 == nil || t.ADX14 == nil {
		return Signal{g, "", CodeNoData}
	}
	// SMA200 takes part only once there is enough history.
	up := t.LastClose > *t.SMA50 && *t.SMA20 > *t.SMA50 && (t.SMA200 == nil || t.LastClose > *t.SMA200)
	down := t.LastClose < *t.SMA50 && *t.SMA20 < *t.SMA50 && (t.SMA200 == nil || t.LastClose < *t.SMA200)
	switch {
	case *t.ADX14 < adxTrending:
		return Signal{g, BiasNeutral, "trend_weak"}
	case up:
		return Signal{g, BiasPositive, "trend_up"}
	case down:
		return Signal{g, BiasNegative, "trend_down"}
	}
	return Signal{g, BiasNeutral, "trend_mixed"}
}

// momentumSignal: RSI and MACD must agree. An extreme RSI is neutral: it persists in a strong trend and
// precedes pullbacks in a flat market, so it gives no direction alone.
func momentumSignal(t *Technical) Signal {
	const g = "momentum"
	if t.RSI14 == nil || t.MACDHistogram == nil {
		return Signal{g, "", CodeNoData}
	}
	switch r, h := *t.RSI14, *t.MACDHistogram; {
	case r >= rsiOverbought:
		return Signal{g, BiasNeutral, "overbought"}
	case r <= rsiOversold:
		return Signal{g, BiasNeutral, "oversold"}
	case r > 50 && h > 0:
		return Signal{g, BiasPositive, "momentum_up"}
	case r < 50 && h < 0:
		return Signal{g, BiasNegative, "momentum_down"}
	}
	return Signal{g, BiasNeutral, "momentum_mixed"}
}

func volumeSignal(t *Technical) Signal {
	const g = "volume"
	switch {
	case t.OBV20Pct == nil:
		return Signal{g, "", CodeNoData}
	case *t.OBV20Pct >= obvFlow:
		return Signal{g, BiasPositive, "volume_up"}
	case *t.OBV20Pct <= -obvFlow:
		return Signal{g, BiasNegative, "volume_down"}
	}
	return Signal{g, BiasNeutral, "volume_balanced"}
}

func rangeSignal(t *Technical) Signal {
	const g = "range"
	switch {
	case t.RangePos60 == nil:
		return Signal{g, "", CodeNoData}
	case *t.RangePos60 >= 100-rangeEdge:
		return Signal{g, BiasPositive, "near_high"}
	case *t.RangePos60 <= rangeEdge:
		return Signal{g, BiasNegative, "near_low"}
	}
	return Signal{g, BiasNeutral, "mid_range"}
}

// volatilitySignal compares the Bollinger width with the symbol's own past. It never has a bias.
func volatilitySignal(t *Technical) Signal {
	const g = "volatility"
	switch {
	case t.BBWidthRank120 == nil:
		return Signal{g, "", CodeNoData}
	case *t.BBWidthRank120 <= squeezeRank:
		return Signal{g, "", "squeeze"}
	case *t.BBWidthRank120 >= expandedRank:
		return Signal{g, "", "expanded"}
	}
	return Signal{g, "", "normal_volatility"}
}
