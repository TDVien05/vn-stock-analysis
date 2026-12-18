package domain

import (
	"errors"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, Zone)
	if err != nil {
		panic(err)
	}
	return t
}

func TestOrderMustBeWholeLots(t *testing.T) {
	for qty, ok := range map[int64]bool{100: true, 1000: true, 0: false, 50: false, 150: false, -100: false} {
		o := Order{Symbol: " fpt ", Side: Buy, Quantity: qty}
		if err := o.Normalize(); (err == nil) != ok {
			t.Errorf("quantity %d: err = %v", qty, err)
		}
	}
}

func TestSellableFromSkipsWeekendsAndHolidays(t *testing.T) {
	// Friday 18th; Monday 21st is a holiday (absent): T+1 = 22nd, T+2 = 23rd.
	days := []string{"2026-12-18", "2026-12-22", "2026-12-23", "2026-12-24"}
	got, err := SellableFrom("2026-12-18", days)
	if err != nil || !got.Equal(at("2026-12-23 13:00")) {
		t.Fatalf("got %v %v", got, err)
	}
	if _, err := SellableFrom("2026-12-23", days); !errors.Is(err, ErrCalendarUnavailable) {
		t.Fatalf("a short list must not be guessed: %v", err)
	}
}

func TestReplayCashCostAndSettlement(t *testing.T) {
	arrive := at("2026-12-16 13:00")
	fee, tax := Charges(Buy, 47600, 1000)
	if fee != 71400 || tax != 0 {
		t.Fatal(fee, tax)
	}
	buy := Fill{Symbol: "FPT", Side: Buy, Quantity: 1000, Price: 47600, Fee: fee, SellableAt: &arrive}
	before := Replay(100_000_000, []Fill{buy}, at("2026-12-16 12:59"))
	if before.Cash != 100_000_000-47_671_400 || before.Positions[0].Sellable != 0 || before.Positions[0].AvgCost() != 47671 {
		t.Fatalf("%+v", before)
	}
	if err := before.Check(Order{"FPT", Sell, 100}, 50000); !errors.Is(err, ErrNotSettled) {
		t.Fatal(err)
	}
	after := Replay(100_000_000, []Fill{buy}, at("2026-12-16 13:00"))
	if err := after.Check(Order{"FPT", Sell, 1000}, 50000); err != nil {
		t.Fatal(err)
	}
	if err := after.Check(Order{"FPT", Sell, 1100}, 50000); !errors.Is(err, ErrInsufficientShares) {
		t.Fatal(err)
	}
	fee, tax = Charges(Sell, 50000, 400)
	sell := Fill{Symbol: "FPT", Side: Sell, Quantity: 400, Price: 50000, Fee: fee, Tax: tax}
	got := Replay(100_000_000, []Fill{buy, sell}, at("2026-12-17 10:00"))
	// proceeds 20,000,000 - 30,000 - 20,000; cost 40% of 47,671,400
	if want := int64(19_950_000 - 19_068_560); *got.Fills[1].PnL != want || got.Realized != want {
		t.Fatalf("pnl %d", got.Realized)
	}
	if got.Cash != 100_000_000-47_671_400+19_950_000 || got.Positions[0].Quantity != 600 || got.Positions[0].Cost != 28_602_840 {
		t.Fatalf("%+v", got)
	}
}

func TestCashMustCoverFee(t *testing.T) {
	b := Replay(10_000_000, nil, at("2026-12-14 10:00"))
	if err := b.Check(Order{"ABC", Buy, 1000}, 10000); !errors.Is(err, ErrInsufficientCash) {
		t.Fatal("exactly the value without the fee must be refused:", err)
	}
}
