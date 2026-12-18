package domain

import "testing"

// lowsOnLine builds n bars whose lows sit one above the line 10 + 0.1*(i-5), except bars 5 and 15 which touch it.
func lowsOnLine(n int) []Candle {
	c := series(make([]float64, n)...)
	for i := range c {
		line := 10 + 0.1*float64(i-5)
		low := line + 1
		if i == 5 || i == 15 {
			low = line
		}
		c[i].Low, c[i].High, c[i].Close, c[i].Open = low, low+2, low+1.5, low+1
	}
	return c
}

func TestSupportLineIsValuedAtTheLastBar(t *testing.T) {
	tech := ComputeTechnical(lowsOnLine(30))
	near(t, "support", tech.Support, 12.4) // 10 + 0.1 * (29 - 5)
	near(t, "vs support", tech.VsSupport, (14.9/12.4-1)*100)
	if tech.Resistance != nil || tech.VsResistance != nil {
		t.Fatal("highs only rise: no swing high, no resistance line")
	}
}

func TestNoValidLineIsNil(t *testing.T) {
	c := lowsOnLine(30)
	c[5].Low, c[15].Low = c[5].Low+1, c[15].Low+1 // lows only rise: no swing low to anchor a line
	tech := ComputeTechnical(c)
	if tech.Support != nil || tech.VsSupport != nil {
		t.Fatalf("no swing, no line: %v", *tech.Support)
	}
	if got := ComputeTechnical(rising(5)); got.Support != nil || got.Resistance != nil {
		t.Fatal("too short")
	}
}
