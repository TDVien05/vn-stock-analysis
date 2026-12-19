package domain

import (
	"time"
)

// IndexSnapshot is the latest state of a market index (e.g. VNINDEX).
type IndexSnapshot struct {
	Name             string
	MarketID         string
	TradingSessionID string
	Value            float64
	PriorValue       float64
	Change           float64
	ChangePercent    float64
	High             float64
	Low              float64
	TotalVolume      int64
	TotalValue       float64 // as DNSE reports it (grossTradeAmount); unit not documented
	Advancers        int
	Decliners        int
	Unchanged        int
	CeilingCount     int
	FloorCount       int
	Time             time.Time // DNSE transaction time
	FetchedAt        time.Time
}

// Candle is one OHLCV bar.
type Candle struct {
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
}

// Series is a list of candles for one instrument and resolution.
type Series struct {
	Type       string
	Symbol     string
	Resolution string
	Candles    []Candle
	FetchedAt  time.Time
}

// Instrument types accepted by DNSE /price/ohlc.
var instrumentTypes = map[string]bool{"STOCK": true, "DERIVATIVE": true, "INDEX": true}

// Resolutions accepted by DNSE /price/ohlc.
var resolutions = map[string]bool{"1": true, "3": true, "5": true, "15": true, "30": true, "1H": true, "1D": true, "1W": true}

// ValidType reports whether t is a known instrument type.
func ValidType(t string) bool { return instrumentTypes[t] }

// DNSEResolution reports whether DNSE /price/ohlc itself serves r. Only these may reach the provider.
func DNSEResolution(r string) bool { return resolutions[r] }

// ValidResolution reports whether the API serves r: DNSE resolutions plus 1M and 1Y, which are
// aggregated from daily bars and never requested from DNSE.
func ValidResolution(r string) bool { return resolutions[r] || r == "1M" || r == "1Y" }
