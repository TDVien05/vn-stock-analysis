package domain

import (
	"math"
	"strings"
	"testing"
)

func f64(v float64) *float64 { return &v }

func TestNormalizeName(t *testing.T) {
	for name, want := range map[string]bool{"": false, "   ": false, " a ": true, strings.Repeat("a", 60): true,
		strings.Repeat("a", 61): false, strings.Repeat("đ", 60): true, strings.Repeat("đ", 61): false} {
		if _, err := NormalizeName(name); (err == nil) != want {
			t.Errorf("%q: %v", name, err)
		}
	}
	if n, _ := NormalizeName("  Bluechips "); n != "Bluechips" {
		t.Errorf("%q", n)
	}
}

func TestCriteriaNormalize(t *testing.T) {
	nan := math.NaN()
	for _, c := range []struct {
		name string
		c    Criteria
		ok   bool
	}{
		{"empty", Criteria{}, false},
		{"blank enums only", Criteria{MarketID: " "}, false},
		{"market", Criteria{MarketID: "sto"}, true},
		{"group", Criteria{GroupID: "EF"}, true},
		{"index", Criteria{Index: "vn30"}, true},
		{"number only", Criteria{MinVolume: f64(0)}, true},
		{"all", Criteria{MarketID: "STX", GroupID: "ST", Index: "HNX30", MinPrice: f64(1), MaxPrice: f64(9), MinChange: f64(-5), MaxChange: f64(5), MinVolume: f64(1), MinValue: f64(1)}, true},
		{"bad market", Criteria{MarketID: "HOSE"}, false},
		{"bad group", Criteria{GroupID: "X"}, false},
		{"bad index", Criteria{Index: "VN 30"}, false},
		{"nan", Criteria{MinPrice: &nan}, false},
		{"inf", Criteria{MinValue: f64(math.Inf(1))}, false},
		{"price min>max", Criteria{MinPrice: f64(5), MaxPrice: f64(4)}, false},
		{"change min>max", Criteria{MinChange: f64(1), MaxChange: f64(-1)}, false},
		{"equal bounds", Criteria{MinChange: f64(1), MaxChange: f64(1)}, true},
	} {
		if _, err := c.c.Normalize(); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	got, _ := Criteria{MarketID: " sto ", Index: "vn30"}.Normalize()
	if got.MarketID != "STO" || got.Index != "VN30" {
		t.Errorf("%+v", got)
	}
}
