package domain

import "testing"

func gradeOf(t *testing.T, style Style, code string, tc *Technical) Status {
	t.Helper()
	for _, c := range Grade(style, tc) {
		if c.Code == code {
			return c.Status
		}
	}
	t.Fatalf("style %s has no criterion %s", style, code)
	return ""
}

func TestGradeThresholdBoundaries(t *testing.T) {
	cases := []struct {
		style Style
		code  string
		edit  func(*Technical, float64)
		in    float64
		want  Status
	}{
		{StyleLongTerm, "volatility", func(t *Technical, v float64) { t.ATR14Pct = ptr(v) }, 2.49, StatusMet},
		{StyleLongTerm, "volatility", func(t *Technical, v float64) { t.ATR14Pct = ptr(v) }, 2.5, StatusPartial},
		{StyleLongTerm, "volatility", func(t *Technical, v float64) { t.ATR14Pct = ptr(v) }, 4, StatusPartial},
		{StyleLongTerm, "volatility", func(t *Technical, v float64) { t.ATR14Pct = ptr(v) }, 4.01, StatusNotMet},
		{StyleLongTerm, "liquidity", func(t *Technical, v float64) { t.AvgValue20 = ptr(v) }, 20, StatusMet},
		{StyleLongTerm, "liquidity", func(t *Technical, v float64) { t.AvgValue20 = ptr(v) }, 19.99, StatusPartial},
		{StyleLongTerm, "liquidity", func(t *Technical, v float64) { t.AvgValue20 = ptr(v) }, 5, StatusPartial},
		{StyleLongTerm, "liquidity", func(t *Technical, v float64) { t.AvgValue20 = ptr(v) }, 4.99, StatusNotMet},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v) }, 50, StatusMet},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v) }, 70, StatusMet},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v) }, 49.99, StatusPartial},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v) }, 70.01, StatusPartial},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v); t.MACDHistogram = ptr(0) }, 60, StatusPartial},
		{StyleSwing, "momentum", func(t *Technical, v float64) { t.RSI14 = ptr(v); t.MACDHistogram = ptr(-1) }, 40, StatusNotMet},
		{StyleSwing, "trend_short", func(t *Technical, v float64) { t.ADX14 = ptr(v) }, 20, StatusMet},
		{StyleSwing, "trend_short", func(t *Technical, v float64) { t.ADX14 = ptr(v) }, 19.99, StatusPartial},
		{StyleLongTerm, "change_long", func(t *Technical, v float64) { t.Change120, t.Change250 = ptr(v), ptr(v) }, 0, StatusNotMet},
		{StyleLongTerm, "change_long", func(t *Technical, v float64) { t.Change120, t.Change250 = ptr(v), ptr(v) }, 0.01, StatusMet},
		{StyleLongTerm, "change_long", func(t *Technical, v float64) { t.Change120, t.Change250 = ptr(v), ptr(-1) }, 5, StatusPartial},
	}
	for _, tc := range cases {
		tech := gradedTechnical()
		tc.edit(tech, tc.in)
		if got := gradeOf(t, tc.style, tc.code, tech); got != tc.want {
			t.Errorf("%s/%s at %v: %s, want %s", tc.style, tc.code, tc.in, got, tc.want)
		}
	}
}

// gradedTechnical is a symbol that meets every criterion.
func gradedTechnical() *Technical {
	return &Technical{
		LastClose: 100, SMA20: ptr(98), SMA50: ptr(95), SMA200: ptr(90), RSI14: ptr(60), MACDHistogram: ptr(0.5),
		ADX14: ptr(30), ATR14Pct: ptr(2), AvgValue20: ptr(50), Change120: ptr(10), Change250: ptr(20),
	}
}

func TestGradeTrendRulesAndMissingInputs(t *testing.T) {
	tech := gradedTechnical()
	for _, st := range Styles {
		for _, c := range Grade(st, tech) {
			if c.Status != StatusMet || len(c.Checks) < 2 {
				t.Errorf("%s/%s: %s with %d checks", st, c.Code, c.Status, len(c.Checks))
			}
		}
	}
	tech.LastClose = 85 // below SMA200, SMA50 still above it, and below SMA20
	if got := gradeOf(t, StyleLongTerm, "trend_long", tech); got != StatusPartial {
		t.Errorf("trend_long = %s", got)
	}
	tech.SMA50 = ptr(80)
	if got := gradeOf(t, StyleLongTerm, "trend_long", tech); got != StatusNotMet {
		t.Errorf("trend_long = %s", got)
	}
	if got := gradeOf(t, StyleSwing, "trend_short", tech); got != StatusPartial { // SMA20 98 > SMA50 80, ADX 30, close below SMA20
		t.Errorf("trend_short = %s", got)
	}
	tech.SMA200 = nil
	tech.ATR14Pct = nil
	if gradeOf(t, StyleLongTerm, "trend_long", tech) != StatusNoData || gradeOf(t, StyleLongTerm, "volatility", tech) != StatusNoData {
		t.Error("a missing input is no_data")
	}
	if c := Grade(StyleLongTerm, tech)[0]; len(c.Checks) != 0 {
		t.Error("no_data carries no checks")
	}
}

func TestGradeStylesHaveTheirCriteria(t *testing.T) {
	codes := func(st Style) (l []string) {
		for _, c := range Grade(st, &Technical{}) {
			l = append(l, c.Code)
		}
		return
	}
	want := map[Style]string{
		StyleLongTerm: "trend_long change_long volatility liquidity",
		StyleCyclical: "trend_long change_long momentum",
		StyleSwing:    "trend_short momentum volatility liquidity",
	}
	for st, w := range want {
		got := ""
		for i, c := range codes(st) {
			if i > 0 {
				got += " "
			}
			got += c
		}
		if got != w {
			t.Errorf("%s: %s, want %s", st, got, w)
		}
	}
}
