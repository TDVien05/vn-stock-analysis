package domain

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
)

// Position is what is still held of one symbol. Cost includes the buy fees (and taxes).
type Position struct {
	Symbol   string
	Quantity int64
	Cost     int64
}

// AvgCost is the weighted average cost per share, in VND.
func (p Position) AvgCost() int64 { return divRound(p.Cost, 1, p.Quantity) }

// Closed is the result of one sell order against the weighted average cost.
type Closed struct {
	TradeID    string
	Symbol     string
	Date       time.Time
	Quantity   int64
	Price      int64
	Proceeds   int64 // price x quantity - fee - tax
	CostBasis  int64
	PnL        int64
	PnLPct     *float64 // nil when the shares cost nothing
	HoldDays   int      // quantity-weighted age of the shares sold
	Tags       []string // the sell's own tags, else those of the buys that built the position
	Emotion    string
	BuyReason  string // of the latest buy of the position
	SellReason string
	Review     string
	// Planned levels of the latest buy that had them, and how far the sell price was from them (%).
	StopLoss    *int64
	TakeProfit  *int64
	VsStopPct   *float64
	VsTargetPct *float64
}

// divRound returns a*b/c rounded; float64 keeps about 15 digits, far more than VND amounts need.
func divRound(a, b, c int64) int64 {
	if c == 0 {
		return 0
	}
	return int64(math.Round(float64(a) * float64(b) / float64(c)))
}

func pct(diff, base int64) *float64 {
	if base == 0 {
		return nil
	}
	v := float64(diff) / float64(base) * 100
	return &v
}

// order sorts by symbol and time. On one date buys come first: the journal has no time of day, and a
// sale must not be refused only because it was typed before that day's purchase.
func order(a, b Trade) int {
	side := func(t Trade) int {
		if t.Side == Buy {
			return 0
		}
		return 1
	}
	return cmp.Or(strings.Compare(a.Symbol, b.Symbol), a.Date.Compare(b.Date), cmp.Compare(side(a), side(b)),
		a.CreatedAt.Compare(b.CreatedAt), strings.Compare(a.ID, b.ID))
}

type book struct {
	qty, cost  int64
	weightDate float64 // average purchase day (days since epoch) of the shares held
	tags       []string
	reason     string
	stop, take *int64
}

// Replay walks the whole ledger with weighted average cost. It returns the open positions (by symbol)
// and one result per sell (oldest first per symbol), or ErrOversell.
func Replay(trades []Trade) ([]Position, []Closed, error) {
	sorted := slices.Clone(trades)
	slices.SortFunc(sorted, order)

	var positions []Position
	var closed []Closed
	var b book
	for i, t := range sorted {
		day := float64(t.Date.Unix() / 86400)
		switch t.Side {
		case Buy:
			b.weightDate = (b.weightDate*float64(b.qty) + day*float64(t.Quantity)) / float64(b.qty+t.Quantity)
			b.qty += t.Quantity
			b.cost += t.Price*t.Quantity + t.Fee + t.Tax
			for _, tag := range t.Tags {
				if !slices.Contains(b.tags, tag) {
					b.tags = append(b.tags, tag)
				}
			}
			if t.Reason != "" {
				b.reason = t.Reason
			}
			if t.StopLoss != nil {
				b.stop = t.StopLoss
			}
			if t.TakeProfit != nil {
				b.take = t.TakeProfit
			}
		case Sell:
			if t.Quantity > b.qty {
				return nil, nil, ErrOversell
			}
			// The last share takes the whole remaining cost, so rounding never leaves a residue.
			basis := b.cost
			if t.Quantity < b.qty {
				basis = divRound(b.cost, t.Quantity, b.qty)
			}
			proceeds := t.Price*t.Quantity - t.Fee - t.Tax
			c := Closed{
				TradeID: t.ID, Symbol: t.Symbol, Date: t.Date, Quantity: t.Quantity, Price: t.Price,
				Proceeds: proceeds, CostBasis: basis, PnL: proceeds - basis, PnLPct: pct(proceeds-basis, basis),
				HoldDays: int(math.Round(day - b.weightDate)), Tags: t.Tags, Emotion: t.Emotion,
				BuyReason: b.reason, SellReason: t.Reason, Review: t.Review, StopLoss: b.stop, TakeProfit: b.take,
			}
			if len(c.Tags) == 0 {
				c.Tags = slices.Clone(b.tags)
			}
			if b.stop != nil {
				c.VsStopPct = pct(t.Price-*b.stop, *b.stop)
			}
			if b.take != nil {
				c.VsTargetPct = pct(t.Price-*b.take, *b.take)
			}
			closed = append(closed, c)
			b.qty -= t.Quantity
			b.cost -= basis
		}
		if i == len(sorted)-1 || sorted[i+1].Symbol != t.Symbol {
			if b.qty > 0 {
				positions = append(positions, Position{Symbol: t.Symbol, Quantity: b.qty, Cost: b.cost})
			}
			b = book{}
		} else if b.qty == 0 {
			b = book{} // a new position starts with its own tags and plan
		}
	}
	return positions, closed, nil
}

// Stats sums up closed trades. A win is a sell with a profit; pointers are nil when there is nothing
// to divide by.
type Stats struct {
	Count   int
	Wins    int
	Losses  int
	Total   int64
	WinRate *float64 // percent of Count
	Average *int64
	AvgWin  *int64
	AvgLoss *int64 // negative
	Best    *Closed
	Worst   *Closed
}

// Summarize computes the statistics of closed.
func Summarize(closed []Closed) Stats {
	var s Stats
	var won, lost int64
	for i := range closed {
		c := &closed[i]
		s.Count++
		s.Total += c.PnL
		switch {
		case c.PnL > 0:
			s.Wins++
			won += c.PnL
			if s.Best == nil || c.PnL > s.Best.PnL {
				s.Best = c
			}
		case c.PnL < 0:
			s.Losses++
			lost += c.PnL
			if s.Worst == nil || c.PnL < s.Worst.PnL {
				s.Worst = c
			}
		}
	}
	avg := func(sum int64, n int) *int64 {
		if n == 0 {
			return nil
		}
		v := divRound(sum, 1, int64(n))
		return &v
	}
	s.Average, s.AvgWin, s.AvgLoss = avg(s.Total, s.Count), avg(won, s.Wins), avg(lost, s.Losses)
	if s.Count > 0 {
		v := float64(s.Wins) / float64(s.Count) * 100
		s.WinRate = &v
	}
	return s
}

// Filter narrows the journal. Zero values mean "any".
type Filter struct {
	Symbol string
	Tag    string
	From   time.Time
	To     time.Time
}

// Match reports whether a symbol, date and tag list pass the filter.
func (f Filter) Match(symbol string, date time.Time, tags []string) bool {
	return (f.Symbol == "" || symbol == f.Symbol) &&
		(f.From.IsZero() || !date.Before(f.From)) &&
		(f.To.IsZero() || !date.After(f.To)) &&
		(f.Tag == "" || slices.ContainsFunc(tags, func(s string) bool { return strings.EqualFold(s, f.Tag) }))
}
