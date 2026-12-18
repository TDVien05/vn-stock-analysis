// Package domain holds the alert entities and decision rules. No external imports.
// Prices are in thousand VND, like the market cache.
package domain

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"
)

// Errors the use cases return. The HTTP adapter maps them to status codes.
var (
	ErrNotFound           = errors.New("alert not found") // also for alerts that belong to someone else
	ErrInvalidSymbol      = errors.New("invalid symbol")
	ErrInvalidKind        = errors.New("invalid alert kind")
	ErrInvalidThreshold   = errors.New("invalid threshold")
	ErrUnknownSymbol      = errors.New("symbol is not listed")
	ErrTooManyAlerts      = errors.New("too many alerts")
	ErrDuplicate          = errors.New("alert already exists")
	ErrAlreadyMet         = errors.New("condition is already met by the last price")
	ErrCatalogUnavailable = errors.New("symbol listing not available yet")
	// ErrNewsUnavailable ends a news pass: search is not configured or its quota is used up.
	ErrNewsUnavailable = errors.New("news search unavailable")
)

// Kind is what an alert watches.
type Kind string

const (
	PriceAbove  Kind = "price_above"
	PriceBelow  Kind = "price_below"
	VolumeSpike Kind = "volume_spike"
	News        Kind = "news"
)

// Limits on thresholds and the volume baseline.
const (
	MaxPrice   = 100000.0 // thousand VND
	MinSpike   = 1.5
	MaxSpike   = 20.0
	VolumeBars = 20 // completed daily bars behind the volume average
	eps        = 1e-9
)

// Zone is Vietnam time; trade days and "armed before today" use it.
var Zone = time.FixedZone("ICT", 7*3600)

// Day is the trade day (YYYY-MM-DD, Vietnam time) of t.
func Day(t time.Time) string { return t.In(Zone).Format("2006-01-02") }

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	return k == PriceAbove || k == PriceBelow || k == VolumeSpike || k == News
}

// IsPrice reports whether k is a one-shot price alert.
func (k Kind) IsPrice() bool { return k == PriceAbove || k == PriceBelow }

// Alert is one rule of one user.
type Alert struct {
	ID              string
	UserID          string
	Symbol          string
	Kind            Kind
	Threshold       float64
	Email           bool
	Locale          string
	Active          bool
	ArmedAt         time.Time
	LastTriggeredAt *time.Time
	CreatedAt       time.Time
}

// Patch is a partial change; nil fields stay as they are.
type Patch struct {
	Threshold *float64
	Active    *bool
	Email     *bool
}

// Quote is the last known market state of a symbol. Time is when the market data was produced.
type Quote struct {
	Last, High, Low float64 // High and Low are of the day
	Volume          int64   // cumulative volume of the day
	Time            time.Time
}

// DayVolume is the volume of one completed trade day.
type DayVolume struct {
	Day    string // YYYY-MM-DD
	Volume int64
}

// SymbolCount is how many distinct users have an active market alert on a symbol.
type SymbolCount struct {
	Symbol string
	Users  int
}

var symbolRe = regexp.MustCompile(`^[A-Z0-9]{1,20}$`)

// NormalizeSymbol upper-cases and validates a ticker.
func NormalizeSymbol(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !symbolRe.MatchString(s) {
		return "", ErrInvalidSymbol
	}
	return s, nil
}

// NormalizeLocale returns "en" or the default "vi".
func NormalizeLocale(l string) string {
	if l == "en" {
		return "en"
	}
	return "vi"
}

// NormalizeThreshold validates a threshold for the kind and rounds it to 2 decimals. News has none (0).
func NormalizeThreshold(k Kind, v float64) (float64, error) {
	if !k.Valid() {
		return 0, ErrInvalidKind
	}
	if k == News {
		return 0, nil
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, ErrInvalidThreshold
	}
	v = math.Round(v*100) / 100
	lo, hi := 0.01, MaxPrice
	if k == VolumeSpike {
		lo, hi = MinSpike, MaxSpike
	}
	if v < lo || v > hi {
		return 0, ErrInvalidThreshold
	}
	return v, nil
}

// PriceMet reports whether a price satisfies a price condition.
func PriceMet(k Kind, threshold, price float64) bool {
	switch k {
	case PriceAbove:
		return price >= threshold-eps
	case PriceBelow:
		return price <= threshold+eps
	}
	return false
}

// HitPrice decides a price alert. Only data newer than armed_at counts, so an alert armed in the evening
// does not fire on the old close. When it was armed before the day of the data, the day's high (above) or
// low (below) is used, so a touch between two polls is not missed; the returned value is the price that
// crossed the threshold.
func (a Alert) HitPrice(q Quote) (float64, bool) {
	if !a.Kind.IsPrice() || q.Last <= 0 || !q.Time.After(a.ArmedAt) {
		return 0, false
	}
	v := q.Last
	if Day(a.ArmedAt) < Day(q.Time) {
		if a.Kind == PriceAbove && q.High > v {
			v = q.High
		}
		if a.Kind == PriceBelow && q.Low > 0 && q.Low < v {
			v = q.Low
		}
	}
	return v, PriceMet(a.Kind, a.Threshold, v)
}

// HitVolume decides a volume alert: today's cumulative volume against threshold times the average of the
// last VolumeBars completed days before the trade day (bars ascending by day). It needs all those bars
// and a positive average. The returned value is the ratio.
func (a Alert) HitVolume(q Quote, bars []DayVolume) (float64, bool) {
	if a.Kind != VolumeSpike || !q.Time.After(a.ArmedAt) {
		return 0, false
	}
	today := Day(q.Time)
	var prior []DayVolume
	for _, b := range bars {
		if b.Day < today {
			prior = append(prior, b)
		}
	}
	if len(prior) < VolumeBars {
		return 0, false
	}
	var sum float64
	for _, b := range prior[len(prior)-VolumeBars:] {
		sum += float64(b.Volume)
	}
	avg := sum / VolumeBars
	if avg <= 0 {
		return 0, false
	}
	ratio := float64(q.Volume) / avg
	return ratio, ratio >= a.Threshold-eps
}
