package domain

import "testing"

func codes(t *Technical) map[string]Signal {
	m := map[string]Signal{}
	for _, s := range Assess(t) {
		m[s.Group] = s
	}
	return m
}

func TestAssessOnStraightTrends(t *testing.T) {
	up := rising(150)
	down := make([]Candle, len(up))
	for i := range up {
		down[i] = up[len(up)-1-i]
		down[i].Time = up[i].Time
	}
	s := codes(ComputeTechnical(up))
	if s["trend"] != (Signal{"trend", BiasPositive, "trend_up"}) || s["volume"].Bias != BiasPositive || s["range"].Bias != BiasPositive {
		t.Fatalf("rising: %+v", s)
	}
	// Only gains: RSI is 100, which is stretched rather than a direction.
	if s["momentum"] != (Signal{"momentum", BiasNeutral, "overbought"}) {
		t.Fatalf("rising momentum: %+v", s["momentum"])
	}
	s = codes(ComputeTechnical(down))
	if s["trend"] != (Signal{"trend", BiasNegative, "trend_down"}) || s["volume"].Bias != BiasNegative || s["range"].Bias != BiasNegative || s["momentum"].Code != "oversold" {
		t.Fatalf("falling: %+v", s)
	}
}

func TestAssessRules(t *testing.T) {
	p := ptr
	base := func() *Technical {
		return &Technical{LastClose: 60, SMA20: p(55), SMA50: p(50), ADX14: p(30), RSI14: p(60), MACDHistogram: p(1),
			OBV20Pct: p(0), RangePos60: p(50), BBWidthRank120: p(50)}
	}
	for name, c := range map[string]struct {
		change      func(*Technical)
		group, code string
		bias        Bias
	}{
		"no SMA200 yet":          {func(*Technical) {}, "trend", "trend_up", BiasPositive},
		"below SMA200":           {func(t *Technical) { t.SMA200 = p(70) }, "trend", "trend_mixed", BiasNeutral},
		"aligned without ADX":    {func(t *Technical) { t.ADX14 = p(19.9) }, "trend", "trend_weak", BiasNeutral},
		"RSI and MACD agree":     {func(*Technical) {}, "momentum", "momentum_up", BiasPositive},
		"RSI and MACD disagree":  {func(t *Technical) { t.MACDHistogram = p(-1) }, "momentum", "momentum_mixed", BiasNeutral},
		"volume edge":            {func(t *Technical) { t.OBV20Pct = p(-10) }, "volume", "volume_down", BiasNegative},
		"volatility has no bias": {func(t *Technical) { t.BBWidthRank120 = p(5) }, "volatility", "squeeze", ""},
	} {
		x := base()
		c.change(x)
		if got := codes(x)[c.group]; got != (Signal{c.group, c.bias, c.code}) {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for g, s := range codes(&Technical{LastClose: 60}) {
		if s != (Signal{g, "", CodeNoData}) {
			t.Errorf("missing data must not become a reading: %+v", s)
		}
	}
}
