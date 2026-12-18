package domain

import (
	"math"
	"testing"
	"time"
)

func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func f64(v float64) *float64 { return &v }

// The cases of frontend price-basis.test.ts.
func TestBasisOf(t *testing.T) {
	friday := &TradeStats{Price: 47.6, Time: ts("2026-12-11T07:45:00Z")} // 14:45 in Vietnam
	limits := func(at string) *SecDef {
		return &SecDef{Reference: 47.6, Ceiling: 50.9, Floor: 44.3, Time: ts(at)}
	}
	for _, c := range []struct {
		name string
		sd   *SecDef
		st   *TradeStats
		prev float64
		want Limits
		ok   bool
	}{
		{"published at night: previous close", limits("2026-12-11T13:49:00Z"), friday, 48.3, Limits{Reference: 48.3}, true},
		{"published next morning: previous close", limits("2026-12-14T01:00:00Z"), friday, 48.3, Limits{Reference: 48.3}, true},
		{"own session", limits("2026-12-11T01:00:00Z"), friday, 48.3, Limits{47.6, 50.9, 44.3}, true},
		{"evening limits, trade on the next day", limits("2026-12-11T13:49:00Z"), &TradeStats{Price: 47.6, Time: ts("2026-12-14T02:15:00Z")}, 48.3, Limits{47.6, 50.9, 44.3}, true},
		{"previous close unknown", limits("2026-12-11T13:49:00Z"), friday, 0, Limits{}, false},
		{"no limits", nil, friday, 48.3, Limits{}, false},
		{"no price", limits("2026-12-11T13:49:00Z"), nil, 48.3, Limits{47.6, 50.9, 44.3}, true},
	} {
		got, ok := BasisOf(c.sd, c.st, c.prev)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got %+v %v", c.name, got, ok)
		}
	}
	basis, _ := BasisOf(limits("2026-12-11T13:49:00Z"), friday, 48.3)
	if pct := (47.6 - basis.Reference) / basis.Reference * 100; math.Abs(pct+1.45) > 0.01 {
		t.Errorf("pct %v", pct)
	}
}

func TestNewBoardRow(t *testing.T) {
	it := Instrument{Symbol: "FPT", MarketID: "STO", SecurityGroupID: "ST", Name: "Cong ty FPT", Indices: []string{"VN30"}}
	live := &StockView{
		SecDef: &SecDef{Reference: 100, Ceiling: 107, Floor: 93, Time: ts("2026-12-17T01:00:00Z")},
		Stats:  &TradeStats{Price: 103, TotalVolume: 5000, Time: ts("2026-12-17T04:00:00Z")},
	}
	eod := &EOD{Symbol: "FPT", Day: "2026-12-17", Close: 102, PrevClose: 100, Volume: 9000, AvgValue20: 5e9}

	r := NewBoardRow(it, live, eod, true)
	if r.Name != "Cong ty FPT" || *r.Price != 103 || *r.Reference != 100 || *r.Ceiling != 107 || *r.Floor != 93 ||
		*r.Volume != 5000 || r.Day != "2026-12-17" || !r.Live || *r.AvgValue20 != 5e9 || math.Abs(*r.ChangePct-3) > 1e-9 || *r.Change != 3 {
		t.Errorf("live row: %+v", r)
	}
	if r := NewBoardRow(it, live, eod, false); r.Live {
		t.Error("not streaming must not be live")
	}

	// A live trade older than the EOD bar loses to it.
	newer := *eod
	newer.Day = "2026-12-18"
	r = NewBoardRow(it, live, &newer, true)
	if *r.Price != 102 || *r.Volume != 9000 || r.Day != "2026-12-18" || r.Live || r.Ceiling != nil {
		t.Errorf("eod wins: %+v", r)
	}

	// Limits already rolled to the next day, previous close known / unknown.
	rolled := *live
	rolled.SecDef = &SecDef{Reference: 103, Ceiling: 110, Floor: 96, Time: ts("2026-12-17T13:00:00Z")}
	rolled.PreviousClose = 100
	r = NewBoardRow(it, &rolled, nil, false)
	if *r.Reference != 100 || r.Ceiling != nil || r.Floor != nil || math.Abs(*r.ChangePct-3) > 1e-9 {
		t.Errorf("rolled: %+v", r)
	}
	rolled.PreviousClose = 0
	r = NewBoardRow(it, &rolled, nil, false)
	if r.Price == nil || r.Reference != nil || r.Change != nil || r.ChangePct != nil {
		t.Errorf("rolled, no previous close: %+v", r)
	}

	// EOD only: previous close 0 means no reference; nothing at all means all nulls.
	r = NewBoardRow(it, nil, &EOD{Day: "2026-12-17", Close: 50, Volume: 1}, false)
	if *r.Price != 50 || r.Reference != nil || r.ChangePct != nil || r.AvgValue20 != nil {
		t.Errorf("eod without prev: %+v", r)
	}
	r = NewBoardRow(it, &StockView{}, &EOD{ScannedFor: "2026-12-17"}, true)
	if r.Price != nil || r.Volume != nil || r.Day != "" || r.Live || r.Indices == nil {
		t.Errorf("empty: %+v", r)
	}
}

func TestBoardFilterValidate(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, c := range []struct {
		name string
		f    BoardFilter
		ok   bool
	}{
		{"empty", BoardFilter{}, true},
		{"all set", BoardFilter{CatalogFilter: CatalogFilter{MarketID: "STO", GroupID: "ST", Index: "VN30"}, Sort: "value", MinPrice: f64(1), MaxPrice: f64(2), MinChange: f64(-3), MaxChange: f64(-1)}, true},
		{"equal bounds", BoardFilter{MinPrice: f64(2), MaxPrice: f64(2)}, true},
		{"bad market", BoardFilter{CatalogFilter: CatalogFilter{MarketID: "XXX"}}, false},
		{"bad group", BoardFilter{CatalogFilter: CatalogFilter{GroupID: "XX"}}, false},
		{"bad index", BoardFilter{CatalogFilter: CatalogFilter{Index: "vn 30"}}, false},
		{"bad sort", BoardFilter{Sort: "name"}, false},
		{"nan", BoardFilter{MinVolume: &nan}, false},
		{"inf", BoardFilter{MinValue: &inf}, false},
		{"price min>max", BoardFilter{MinPrice: f64(3), MaxPrice: f64(2)}, false},
		{"change min>max", BoardFilter{MinChange: f64(1), MaxChange: f64(-1)}, false},
	} {
		if err := c.f.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
