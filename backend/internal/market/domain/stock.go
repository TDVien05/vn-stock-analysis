package domain

import (
	"time"
)

// Instrument is the static description of a listed symbol.
type Instrument struct {
	Symbol          string
	MarketID        string
	SecurityGroupID string
	ShortName       string
	Name            string
	ListedDate      string
	Indices         []string
}

// SecDef holds the trading limits of the day for one symbol and board.
type SecDef struct {
	Symbol    string
	MarketID  string
	BoardID   string
	Reference float64 // basicPrice
	Ceiling   float64
	Floor     float64
	Status    string // HALT or NO_HALT
	Time      time.Time
}

// Level is one price level of the order book.
type Level struct {
	Price    float64
	Quantity int64
}

// Quote is the best bid/offer levels for one symbol.
type Quote struct {
	Symbol     string
	Bids       []Level
	Offers     []Level
	TotalBid   int64
	TotalOffer int64
	Time       time.Time
}

// Trade is one matched order.
type Trade struct {
	Time     time.Time
	Price    float64
	Quantity int64
	Side     string // BUY, SELL, or empty when unknown
}

// TradeStats is the intraday summary that comes with every match.
type TradeStats struct {
	Symbol      string
	Price       float64 // last matched price
	Quantity    int64   // last matched quantity
	TotalVolume int64
	TotalValue  float64 // as DNSE reports it (grossTradeAmount); unit not documented
	Open        float64
	High        float64
	Low         float64
	Time        time.Time
}

// Foreign is the cumulative foreign-investor activity of the day.
type Foreign struct {
	Symbol      string
	BuyVolume   int64
	SellVolume  int64
	BuyValue    int64
	SellValue   int64
	RoomLimit   int64 // foreignerOrderLimitQuantity
	BuyRoomLeft int64 // foreignerBuyPossibleQuantity
	Time        time.Time
}

// Tick is a realtime match: the new summary plus the single trade.
type Tick struct {
	Stats TradeStats
	Trade Trade
}

// StockView is everything cached for one tracked symbol. Missing parts are nil/empty.
type StockView struct {
	Symbol     string
	Instrument *Instrument
	SecDef     *SecDef
	Stats      *TradeStats
	Quote      *Quote
	Trades     []Trade // newest first
	Foreign    *Foreign
	// PreviousClose is the close of the session before the one of the last match; 0 when unknown. It is
	// what the change is measured against once SecDef already holds the next session's reference.
	PreviousClose float64
	// Pending means the symbol exists but the worker has not started tracking it yet; a request was queued.
	Pending bool
}

// CloseBefore returns the close of the last daily candle before the exchange date of at. It returns 0
// unless the series also reaches that date, so an outdated series cannot pass an older close off as
// the previous one.
func CloseBefore(daily []Candle, at time.Time) float64 {
	const day = "2006-01-02"
	target := at.In(VNZone).Format(day)
	prev, reached := 0.0, false
	for _, c := range daily { // oldest first
		if d := c.Time.In(VNZone).Format(day); d < target {
			prev = c.Close
		} else {
			reached = true
		}
	}
	if !reached {
		return 0
	}
	return prev
}

// Empty reports whether nothing is cached for the symbol.
func (v StockView) Empty() bool {
	return v.Instrument == nil && v.SecDef == nil && v.Stats == nil && v.Quote == nil && len(v.Trades) == 0 && v.Foreign == nil
}
