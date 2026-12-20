package domain

// Status is the fixed-rule grade of one criterion (BUSINESS.md section 4). The thresholds are
// the owner's (docs/BACKLOG.md, C4); the model explains the grades and never re-grades.
type Status string

const (
	StatusMet     Status = "met"
	StatusPartial Status = "partial"
	StatusNotMet  Status = "not_met"
	StatusNoData  Status = "no_data" // an input is missing
)

// Thresholds of the grades.
const (
	GradeATRMet        = 2.5 // ATR14 as percent of the close: below is met, up to GradeATRPartial is partial
	GradeATRPartial    = 4.0
	GradeValueMet      = 20.0 // average trading value of 20 bars, billion VND: from here met, from GradeValuePartial partial
	GradeValuePartial  = 5.0
	GradeRSIMomentumLo = 50.0 // RSI14 within this and rsiOverbought (both inclusive) is a healthy momentum
)

// CheckValue is one number a check compared.
type CheckValue struct {
	Name  string
	Value float64
}

// Check is one yes/no test of a criterion, with the numbers it used so a reader sees why.
type Check struct {
	Code   string
	Pass   bool
	Values []CheckValue
}

// Criterion is one criterion of a style with its grade and checks (none when there is no data).
type Criterion struct {
	Code   string
	Status Status
	Checks []Check
}

var styleCriteria = map[Style][]string{
	StyleLongTerm: {"trend_long", "change_long", "volatility", "liquidity"},
	StyleCyclical: {"trend_long", "change_long", "momentum"},
	StyleSwing:    {"trend_short", "momentum", "volatility", "liquidity"},
}

// Grade grades every criterion the style has: all checks pass is met, some is partial, none is not met.
// A criterion with a missing input is no_data. Tiered thresholds are written as two nested checks (below
// 2.5, up to 4), so the same rule covers them.
func Grade(style Style, t *Technical) []Criterion {
	codes := styleCriteria[style]
	out := make([]Criterion, 0, len(codes))
	for _, code := range codes {
		c := Criterion{Code: code, Status: StatusNoData}
		if checks := gradeChecks[code](t); checks != nil {
			c.Checks = checks
			pass := 0
			for _, k := range checks {
				if k.Pass {
					pass++
				}
			}
			switch pass {
			case len(checks):
				c.Status = StatusMet
			case 0:
				c.Status = StatusNotMet
			default:
				c.Status = StatusPartial
			}
		}
		out = append(out, c)
	}
	return out
}

func check(code string, pass bool, v ...CheckValue) Check {
	return Check{Code: code, Pass: pass, Values: v}
}

func val(name string, v float64) CheckValue { return CheckValue{name, v} }

// gradeChecks builds the checks of each criterion; nil means an input is missing.
var gradeChecks = map[string]func(*Technical) []Check{
	"trend_long": func(t *Technical) []Check {
		if t.SMA50 == nil || t.SMA200 == nil {
			return nil
		}
		return []Check{
			check("close_above_sma200", t.LastClose > *t.SMA200, val("close", t.LastClose), val("sma200", *t.SMA200)),
			check("sma50_above_sma200", *t.SMA50 > *t.SMA200, val("sma50", *t.SMA50), val("sma200", *t.SMA200)),
		}
	},
	"change_long": func(t *Technical) []Check {
		if t.Change120 == nil || t.Change250 == nil {
			return nil
		}
		return []Check{
			check("change120_positive", *t.Change120 > 0, val("change120", *t.Change120)),
			check("change250_positive", *t.Change250 > 0, val("change250", *t.Change250)),
		}
	},
	"volatility": func(t *Technical) []Check {
		if t.ATR14Pct == nil {
			return nil
		}
		a := *t.ATR14Pct
		return []Check{
			check("atr_below_met", a < GradeATRMet, val("atr14Pct", a)),
			check("atr_within_partial", a <= GradeATRPartial, val("atr14Pct", a)),
		}
	},
	"liquidity": func(t *Technical) []Check {
		if t.AvgValue20 == nil {
			return nil
		}
		v := *t.AvgValue20
		return []Check{
			check("value_reaches_met", v >= GradeValueMet, val("avgValue20", v)),
			check("value_reaches_partial", v >= GradeValuePartial, val("avgValue20", v)),
		}
	},
	"trend_short": func(t *Technical) []Check {
		if t.SMA20 == nil || t.SMA50 == nil || t.ADX14 == nil {
			return nil
		}
		return []Check{
			check("close_above_sma20", t.LastClose > *t.SMA20, val("close", t.LastClose), val("sma20", *t.SMA20)),
			check("sma20_above_sma50", *t.SMA20 > *t.SMA50, val("sma20", *t.SMA20), val("sma50", *t.SMA50)),
			check("adx_trending", *t.ADX14 >= adxTrending, val("adx14", *t.ADX14)),
		}
	},
	"momentum": func(t *Technical) []Check {
		if t.RSI14 == nil || t.MACDHistogram == nil {
			return nil
		}
		return []Check{
			check("rsi_in_band", *t.RSI14 >= GradeRSIMomentumLo && *t.RSI14 <= rsiOverbought, val("rsi14", *t.RSI14)),
			check("macd_hist_positive", *t.MACDHistogram > 0, val("macdHistogram", *t.MACDHistogram)),
		}
	},
}
