package domain

import (
	"errors"
	"math"
	"testing"
	"time"
)

func day(d int) time.Time { return time.Date(2026, 3, d, 0, 0, 0, 0, time.UTC) }

func trade(id, side string, d int, price, qty, fee, tax int64, tags ...string) Trade {
	return Trade{ID: id, Symbol: "HPG", Side: side, Date: day(d), Price: price, Quantity: qty, Fee: fee, Tax: tax,
		Tags: tags, CreatedAt: day(d)}
}

// Hand computed: buy 100 at 20,000 (fee 3,000), buy 300 at 24,000 (fee 10,800): cost 9,213,800 for 400,
// average 23,034.5. Selling 100 at 30,000 with fee 4,500 and tax 3,000 removes 2,303,450.
func TestReplayWeightedAverage(t *testing.T) {
	stop := int64(25000)
	first := trade("a", Buy, 2, 20000, 100, 3000, 0, "swing")
	second := trade("b", Buy, 6, 24000, 300, 10800, 0)
	second.StopLoss = &stop
	pos, closed, err := Replay([]Trade{trade("s", Sell, 12, 30000, 100, 4500, 3000), second, first})
	if err != nil || len(pos) != 1 || len(closed) != 1 {
		t.Fatalf("%v %v %v", pos, closed, err)
	}
	c := closed[0]
	if c.CostBasis != 2303450 || c.Proceeds != 2992500 || c.PnL != 689050 {
		t.Fatalf("%+v", c)
	}
	if pos[0].Quantity != 300 || pos[0].Cost != 9213800-2303450 || pos[0].AvgCost() != 23035 {
		t.Fatalf("%+v %d", pos[0], pos[0].AvgCost())
	}
	// average purchase day is 2 + 0.75*4 = 5, sold on day 12
	if c.HoldDays != 7 || c.Tags[0] != "swing" || math.Abs(*c.VsStopPct-20) > 1e-9 || c.VsTargetPct != nil {
		t.Fatalf("%+v", c)
	}
}

func TestReplayClosingAllLeavesNoResidueAndStartsAfresh(t *testing.T) {
	pos, closed, err := Replay([]Trade{
		trade("a", Buy, 2, 10000, 3, 1, 0, "old"),
		trade("s1", Sell, 3, 11000, 1, 0, 0),
		trade("s2", Sell, 4, 9000, 2, 0, 0),
		trade("b", Buy, 5, 12000, 10, 0, 0, "new"),
		trade("s3", Sell, 6, 12000, 5, 0, 0),
	})
	if err != nil || len(closed) != 3 || closed[0].CostBasis+closed[1].CostBasis != 30001 {
		t.Fatalf("%v %v %v", pos, closed, err)
	}
	if closed[2].CostBasis != 60000 || len(closed[2].Tags) != 1 || closed[2].Tags[0] != "new" || pos[0].Quantity != 5 {
		t.Fatalf("%+v %+v", closed[2], pos)
	}
}

func TestReplayOversellAndSameDayOrder(t *testing.T) {
	sell := trade("s", Sell, 2, 20000, 100, 0, 0)
	sell.CreatedAt = day(1) // typed before that day's buy
	if _, _, err := Replay([]Trade{sell, trade("a", Buy, 2, 19000, 100, 0, 0)}); err != nil {
		t.Fatalf("same-day buy must count first: %v", err)
	}
	if _, _, err := Replay([]Trade{trade("a", Buy, 3, 19000, 100, 0, 0), sell}); !errors.Is(err, ErrOversell) {
		t.Fatalf("selling before the purchase date: %v", err)
	}
	other := trade("b", Buy, 1, 1000, 1000, 0, 0)
	other.Symbol = "FPT"
	if _, _, err := Replay([]Trade{other, sell}); !errors.Is(err, ErrOversell) {
		t.Fatalf("shares of another symbol do not count: %v", err)
	}
}

func TestSummarize(t *testing.T) {
	s := Summarize([]Closed{{PnL: 300}, {PnL: -100}, {PnL: 500}, {PnL: 0}})
	if s.Count != 4 || s.Wins != 2 || s.Losses != 1 || s.Total != 700 || *s.WinRate != 50 ||
		*s.Average != 175 || *s.AvgWin != 400 || *s.AvgLoss != -100 || s.Best.PnL != 500 || s.Worst.PnL != -100 {
		t.Fatalf("%+v", s)
	}
	if e := Summarize(nil); e.WinRate != nil || e.Average != nil || e.Best != nil {
		t.Fatalf("%+v", e)
	}
}

func TestValidate(t *testing.T) {
	ok := Trade{Symbol: "HPG", Side: Buy, Date: day(2), Price: 20000, Quantity: 100}
	if err := ok.Validate(day(3)); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Trade){
		"thousands typed": func(x *Trade) { x.Price = 20 },
		"future":          func(x *Trade) { x.Date = day(4) },
		"free sell":       func(x *Trade) { x.Side, x.Price = Sell, 0 },
		"no quantity":     func(x *Trade) { x.Quantity = 0 },
		"side":            func(x *Trade) { x.Side = "short" },
		"emotion":         func(x *Trade) { x.Emotion = "x" },
	} {
		x := ok
		mutate(&x)
		if x.Validate(day(3)) == nil {
			t.Errorf("%s accepted", name)
		}
	}
	bonus := ok
	bonus.Price = 0
	if bonus.Validate(day(3)) != nil {
		t.Error("free shares must be accepted")
	}
}

func TestImageType(t *testing.T) {
	if ImageType([]byte("\x89PNG\r\n\x1a\nxx")) != "image/png" || ImageType([]byte{0xFF, 0xD8, 0xFF, 0}) != "image/jpeg" ||
		ImageType([]byte("RIFF0000WEBPVP8 ")) != "image/webp" || ImageType([]byte("<svg/>")) != "" {
		t.Fatal("magic bytes")
	}
}
