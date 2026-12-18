package domain

// Event kinds pushed by the realtime feed.
const (
	EventIndex  = "index"
	EventCandle = "candle"
	EventTrade  = "trade"
	EventQuote  = "quote"
)

// CandleUpdate is a forming (or just changed) candle for one instrument.
type CandleUpdate struct {
	Type       string
	Symbol     string
	Resolution string
	Candle     Candle
}

// Event is one realtime update. Exactly one of Index, Candle, Tick or Quote is set, matching Kind.
type Event struct {
	Kind   string
	Index  *IndexSnapshot
	Candle *CandleUpdate
	Tick   *Tick
	Quote  *Quote
}

// StreamSpec says what the worker subscribes to: index snapshots and candles for the same indices.
type StreamSpec struct {
	Indices          []string
	Symbols          []string // tracked stocks: matches, order book and candles
	CandleResolution string   // e.g. "1D"
}
