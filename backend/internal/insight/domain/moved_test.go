package domain

import "testing"

func base() *Technical {
	return &Technical{LastClose: 100, RSI14: ptr(50), SMA20: ptr(98), SMA50: ptr(95), SMA200: ptr(90)}
}

func TestMoved(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*Technical)
		moved bool
	}{
		{"same numbers", func(*Technical) {}, false},
		{"small drift", func(n *Technical) { n.LastClose = 101.9; n.RSI14 = ptr(55) }, false},
		{"close up more than 2%", func(n *Technical) { n.LastClose = 102.1 }, true},
		{"close down more than 2%", func(n *Technical) { n.LastClose = 97.9; n.SMA20 = ptr(90) }, true},
		{"RSI crosses 30", func(n *Technical) { n.RSI14 = ptr(29.9) /* old 50 */ }, true},
		{"RSI crosses 70", func(n *Technical) { n.RSI14 = ptr(70.1) }, true},
		{"RSI moves inside 30-70", func(n *Technical) { n.RSI14 = ptr(69.9) }, false},
		{"close crosses SMA20", func(n *Technical) { n.LastClose = 100; n.SMA20 = ptr(100.5) }, true},
		{"close crosses SMA50", func(n *Technical) { n.SMA50 = ptr(101) }, true},
		{"close crosses SMA200", func(n *Technical) { n.SMA200 = ptr(101) }, true},
		{"RSI disappears", func(n *Technical) { n.RSI14 = nil }, true},
		{"SMA200 appears", func(n *Technical) { n.SMA200 = nil }, true},
	}
	for _, tc := range cases {
		n := base()
		tc.edit(n)
		if got := Moved(base(), n); got != tc.moved {
			t.Errorf("%s: Moved = %v, want %v", tc.name, got, tc.moved)
		}
	}
	// SMA200 present in the new one only.
	o := base()
	o.SMA200 = nil
	if !Moved(o, base()) {
		t.Error("an indicator that appears is a move")
	}
	if !Moved(nil, base()) || !Moved(base(), nil) {
		t.Error("a missing side counts as moved")
	}
}
