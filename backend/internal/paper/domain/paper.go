// Package domain holds the rules of virtual trading: play money, board lots, fees, weighted average
// cost and T+2 settlement of bought shares. All money is whole VND. No order ever leaves the system.
package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	ErrInvalid             = errors.New("invalid order")
	ErrUnknownSymbol       = errors.New("unknown symbol")
	ErrMarketClosed        = errors.New("market is not matching orders")
	ErrPriceUnavailable    = errors.New("no current price")
	ErrCalendarUnavailable = errors.New("trading calendar not available")
	ErrInsufficientCash    = errors.New("not enough cash")
	ErrInsufficientShares  = errors.New("not enough shares")
	ErrNotSettled          = errors.New("shares have not arrived yet")
	ErrTooManyOrders       = errors.New("too many orders")
)

const (
	Buy  = "buy"
	Sell = "sell"

	// LotSize is the board lot: quantities are multiples of it.
	LotSize = 100
	// MaxQuantity keeps price x quantity far from overflow.
	MaxQuantity = 10_000_000

	// Rates in basis points: 0.15% fee on both sides, 0.1% tax on sells.
	FeeBps = 15
	TaxBps = 10

	// SettlementDays is T+2; bought shares can be sold from SettlementHour (ICT) of that day.
	SettlementDays = 2
	SettlementHour = 13
)

// Zone is Vietnam time.
var Zone = time.FixedZone("ICT", 7*3600)

// Fill is one filled virtual order.
type Fill struct {
	ID         string
	Symbol     string
	Side       string
	Quantity   int64
	Price      int64
	Fee        int64
	Tax        int64
	FilledAt   time.Time
	SellableAt *time.Time // buys only
	// PnL is the realized profit of a sell, set by Replay.
	PnL *int64
}

// Order is what the user asks for: the price is the market's, never the user's.
type Order struct {
	Symbol   string
	Side     string
	Quantity int64
}

var symbolRe = regexp.MustCompile(`^[A-Z0-9]{1,12}$`)

// Normalize trims and upper-cases, then checks the order.
func (o *Order) Normalize() error {
	o.Symbol = strings.ToUpper(strings.TrimSpace(o.Symbol))
	switch {
	case !symbolRe.MatchString(o.Symbol),
		o.Side != Buy && o.Side != Sell,
		o.Quantity <= 0, o.Quantity > MaxQuantity, o.Quantity%LotSize != 0:
		return ErrInvalid
	}
	return nil
}

func rate(value, bps int64) int64 { return (value*bps + 5000) / 10000 }

// Charges returns the fee and tax of an order, rounded to the nearest dong.
func Charges(side string, price, quantity int64) (fee, tax int64) {
	value := price * quantity
	fee = rate(value, FeeBps)
	if side == Sell {
		tax = rate(value, TaxBps)
	}
	return fee, tax
}

// SellableFrom is when shares bought on tradeDate arrive: SettlementHour of the second working day
// after it. workingDates are "YYYY-MM-DD" in order; a list that does not reach that far is an error,
// never a guess that could skip a holiday.
func SellableFrom(tradeDate string, workingDates []string) (time.Time, error) {
	n := 0
	for _, d := range workingDates {
		if d <= tradeDate {
			continue
		}
		if n++; n == SettlementDays {
			day, err := time.ParseInLocation("2006-01-02", d, Zone)
			if err != nil {
				return time.Time{}, ErrCalendarUnavailable
			}
			return day.Add(SettlementHour * time.Hour), nil
		}
	}
	return time.Time{}, ErrCalendarUnavailable
}

// Position is an open holding.
type Position struct {
	Symbol   string
	Quantity int64
	Sellable int64
	Cost     int64 // of the whole quantity, buy fees included
	// NextArrival is when the earliest pending shares become sellable.
	NextArrival *time.Time
}

// AvgCost is the weighted average cost per share.
func (p Position) AvgCost() int64 {
	if p.Quantity == 0 {
		return 0
	}
	return (p.Cost + p.Quantity/2) / p.Quantity
}

// Book is the account computed from its fills.
type Book struct {
	Cash      int64
	Realized  int64
	Positions []Position // by symbol
	Fills     []Fill     // oldest first, sells carry PnL
}

// Replay computes the account from fills in time order. Sale money is usable at once.
func Replay(initialCash int64, fills []Fill, now time.Time) Book {
	b := Book{Cash: initialCash, Fills: slices.Clone(fills)}
	held := map[string]*Position{}
	for i := range b.Fills {
		f := &b.Fills[i]
		p := held[f.Symbol]
		if p == nil {
			p = &Position{Symbol: f.Symbol}
			held[f.Symbol] = p
		}
		value := f.Price * f.Quantity
		if f.Side == Buy {
			b.Cash -= value + f.Fee
			p.Quantity += f.Quantity
			p.Cost += value + f.Fee
			if f.SellableAt != nil && now.Before(*f.SellableAt) {
				if p.NextArrival == nil || f.SellableAt.Before(*p.NextArrival) {
					p.NextArrival = f.SellableAt
				}
			} else {
				p.Sellable += f.Quantity
			}
			continue
		}
		cost := p.Cost
		if f.Quantity < p.Quantity {
			// Rounded share of the cost; the last sell takes what is left, so nothing drifts.
			cost = int64(float64(p.Cost)*float64(f.Quantity)/float64(p.Quantity) + 0.5)
		}
		proceeds := value - f.Fee - f.Tax
		pnl := proceeds - cost
		f.PnL = &pnl
		b.Cash += proceeds
		b.Realized += pnl
		p.Quantity -= f.Quantity
		p.Sellable -= f.Quantity
		p.Cost -= cost
	}
	for _, p := range held {
		if p.Quantity > 0 {
			b.Positions = append(b.Positions, *p)
		}
	}
	slices.SortFunc(b.Positions, func(a, z Position) int { return strings.Compare(a.Symbol, z.Symbol) })
	return b
}

// Check says whether the account can take the order at that price.
func (b Book) Check(o Order, price int64) error {
	fee, _ := Charges(o.Side, price, o.Quantity)
	if o.Side == Buy {
		if price*o.Quantity+fee > b.Cash {
			return ErrInsufficientCash
		}
		return nil
	}
	for _, p := range b.Positions {
		if p.Symbol != o.Symbol {
			continue
		}
		switch {
		case o.Quantity > p.Quantity:
			return ErrInsufficientShares
		case o.Quantity > p.Sellable:
			return ErrNotSettled
		}
		return nil
	}
	return ErrInsufficientShares
}
