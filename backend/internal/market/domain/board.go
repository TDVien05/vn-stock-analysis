package domain

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
)

// BoardRow is one line of the market board. A nil pointer means unknown (JSON null), never zero.
type BoardRow struct {
	Symbol     string
	Name       string
	MarketID   string
	GroupID    string
	Indices    []string
	Day        string // trade day of Price (YYYY-MM-DD, Vietnam time); "" = no price
	Price      *float64
	Reference  *float64
	Ceiling    *float64
	Floor      *float64
	Change     *float64
	ChangePct  *float64
	Volume     *int64
	AvgValue20 *float64 // VND
	Live       bool     // the price comes from the realtime stream
	Sector     *string  // from the imported company profile
	MarketCap  *float64 // VND: shares outstanding x Price x 1000; nil when either is unknown
}

// Limits are the reference and bounds a price is measured against. Zero ceiling/floor = not known.
type Limits struct{ Reference, Ceiling, Floor float64 }

// BasisOf picks the limits the last trade belongs to. Limits published after 15:00 (Vietnam) are for a
// later day: DNSE then already sends the next session's reference, which equals the last close, so the
// previous close is the reference and that session's ceiling and floor are unknown. ok=false: it cannot
// be told, so show no change rather than a wrong one. Same rule as the frontend's basisOf.
func BasisOf(sd *SecDef, st *TradeStats, prevClose float64) (Limits, bool) {
	if sd == nil {
		return Limits{}, false
	}
	own := Limits{Reference: sd.Reference, Ceiling: sd.Ceiling, Floor: sd.Floor}
	if st == nil || sd.Time.IsZero() || st.Time.IsZero() {
		return own, true
	}
	const day = "2006-01-02"
	if sd.Time.Add(9*time.Hour).In(VNZone).Format(day) <= st.Time.In(VNZone).Format(day) {
		return own, true
	}
	if prevClose > 0 {
		return Limits{Reference: prevClose}, true
	}
	return Limits{}, false
}

func pos(v float64) *float64 {
	if v > 0 {
		return &v
	}
	return nil
}

func (r *BoardRow) setPrice(price float64, lim Limits, limOK bool) {
	r.Price = &price
	if !limOK {
		return
	}
	r.Reference, r.Ceiling, r.Floor = pos(lim.Reference), pos(lim.Ceiling), pos(lim.Floor)
	if lim.Reference > 0 {
		ch := price - lim.Reference
		pct := ch / lim.Reference * 100
		r.Change, r.ChangePct = &ch, &pct
	}
}

// NewBoardRow joins the listing entry with what is cached. view is the live cache of a tracked symbol
// (nil when untracked), e the end-of-day summary (nil when not swept yet), streaming whether the symbol
// has realtime data. A live trade older than the end-of-day bar loses to it.
func NewBoardRow(it Instrument, view *StockView, e *EOD, streaming bool) BoardRow {
	r := BoardRow{Symbol: it.Symbol, Name: it.ShortName, MarketID: it.MarketID, GroupID: it.SecurityGroupID,
		Indices: append([]string{}, it.Indices...)}
	if r.Name == "" {
		r.Name = it.Name
	}
	if e != nil {
		r.AvgValue20 = pos(e.AvgValue20)
	}
	if view != nil && view.Stats != nil && view.Stats.Price > 0 {
		day := view.Stats.Time.In(VNZone).Format("2006-01-02")
		if e == nil || e.Day == "" || e.Day <= day {
			lim, ok := BasisOf(view.SecDef, view.Stats, view.PreviousClose)
			r.setPrice(view.Stats.Price, lim, ok)
			v := view.Stats.TotalVolume
			r.Volume, r.Day, r.Live = &v, day, streaming
			return r
		}
	}
	if e != nil && e.Day != "" && e.Close > 0 {
		r.setPrice(e.Close, Limits{Reference: e.PrevClose}, true)
		v := e.Volume
		r.Volume, r.Day = &v, e.Day
	}
	return r
}

// Board sort keys and the filter the board accepts.
const (
	SortSymbol = "symbol"
	SortPrice  = "price"
	SortChange = "change"
	SortVolume = "volume"
	SortValue  = "value"
	SortCap    = "cap"
)

// ErrInvalidBoardFilter is returned by BoardFilter.Validate.
var ErrInvalidBoardFilter = errors.New("invalid board filter")

// BoardFilter selects, sorts and pages board rows. Nil numbers mean "any"; a numeric filter drops rows
// where that field is unknown. Prices are thousand VND, changes percent, volume shares, value VND.
type BoardFilter struct {
	CatalogFilter
	MinPrice, MaxPrice   *float64
	MinChange, MaxChange *float64
	MinVolume, MinValue  *float64
	Sector               string   // exact match after trimming
	MinCap, MaxCap       *float64 // market cap, VND
	Sort                 string   // "" = rank order with a query, else symbol
	Desc                 bool
}

// Validate checks enums and ranges: finite numbers, min not above max.
func (f BoardFilter) Validate() error {
	if f.Sort != "" && !slices.Contains([]string{SortSymbol, SortPrice, SortChange, SortVolume, SortValue, SortCap}, f.Sort) {
		return ErrInvalidBoardFilter
	}
	if f.MarketID != "" && !slices.Contains([]string{"STO", "STX", "UPX"}, f.MarketID) ||
		f.GroupID != "" && !slices.Contains([]string{"ST", "EF"}, f.GroupID) ||
		f.Index != "" && !ValidSymbol(f.Index) || len([]rune(f.Query)) > 60 || len([]rune(strings.TrimSpace(f.Sector))) > MaxSectorRunes {
		return ErrInvalidBoardFilter
	}
	for _, p := range []*float64{f.MinPrice, f.MaxPrice, f.MinChange, f.MaxChange, f.MinVolume, f.MinValue, f.MinCap, f.MaxCap} {
		if p != nil && (math.IsNaN(*p) || math.IsInf(*p, 0)) {
			return ErrInvalidBoardFilter
		}
	}
	if above(f.MinPrice, f.MaxPrice) || above(f.MinChange, f.MaxChange) || above(f.MinCap, f.MaxCap) {
		return ErrInvalidBoardFilter
	}
	return nil
}

func above(lo, hi *float64) bool { return lo != nil && hi != nil && *lo > *hi }

// BoardPage is one page of rows. WithData and Listed count the whole listing, not the filtered rows.
type BoardPage struct {
	Items    []BoardRow
	Total    int
	Page     int
	PageSize int
	WithData int
	Listed   int
}
