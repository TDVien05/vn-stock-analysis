// Package domain holds the trading journal's entities and rules. Money is VND, quantity is shares.
package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrInvalid            = errors.New("invalid trade")
	ErrUnknownSymbol      = errors.New("symbol is not listed")
	ErrCatalogUnavailable = errors.New("symbol listing not available")
	// ErrOversell: the change would sell more shares than are held at that date.
	ErrOversell         = errors.New("selling more shares than held")
	ErrTooManyTrades    = errors.New("too many trades")
	ErrTooManyImages    = errors.New("too many images")
	ErrImageType        = errors.New("image must be PNG, JPEG or WebP")
	ErrImageTooLarge    = errors.New("image is too large")
	ErrNothingToReview  = errors.New("no closed trade to review")
	ErrLLMNotConfigured = errors.New("LLM is not configured")
	ErrLLMFailed        = errors.New("LLM call failed")
)

// Sides.
const (
	Buy  = "buy"
	Sell = "sell"
)

// Limits of one field.
const (
	MinPrice  = 100         // VND; below this the user most likely typed thousands (47.6 for 47,600)
	MaxPrice  = 100_000_000 // VND per share
	MaxQty    = 1_000_000_000
	MaxCharge = 10_000_000_000_000 // fee or tax, VND
	MaxNote   = 2000
	MaxTags   = 10
	MaxTagLen = 30
)

// Emotions the form offers; empty means not said.
var Emotions = []string{"", "calm", "confident", "fomo", "fear", "greed", "impatient"}

var symbolRe = regexp.MustCompile(`^[A-Z0-9]{2,12}$`)

// Image is a chart screenshot attached to a trade.
type Image struct {
	ID          string
	TradeID     string
	ObjectKey   string
	ContentType string
	Size        int64
	CreatedAt   time.Time
}

// Trade is one order the user typed in.
type Trade struct {
	ID         string
	UserID     string
	Symbol     string
	Side       string
	Date       time.Time // calendar date, UTC midnight
	Price      int64     // VND per share; 0 only for shares received free (bonus, stock dividend)
	Quantity   int64
	Fee        int64
	Tax        int64
	Reason     string
	TakeProfit *int64
	StopLoss   *int64
	Emotion    string
	Tags       []string
	Review     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Images     []Image
}

// Normalize trims the text fields and removes repeated tags.
func (t *Trade) Normalize() {
	t.Symbol = strings.ToUpper(strings.TrimSpace(t.Symbol))
	t.Side = strings.ToLower(strings.TrimSpace(t.Side))
	t.Reason = strings.TrimSpace(t.Reason)
	t.Review = strings.TrimSpace(t.Review)
	tags := make([]string, 0, len(t.Tags))
	for _, tag := range t.Tags {
		tag = strings.Join(strings.Fields(tag), " ")
		if tag != "" && !slices.ContainsFunc(tags, func(x string) bool { return strings.EqualFold(x, tag) }) {
			tags = append(tags, tag)
		}
	}
	t.Tags = tags
}

// Validate checks a normalized trade. today is the current exchange date (UTC midnight).
func (t Trade) Validate(today time.Time) error {
	if t.Problem(today) != "" {
		return ErrInvalid
	}
	return nil
}

// Problem names the first rule a normalized trade breaks ("" when it is fine). The names are the row
// codes of a CSV import.
func (t Trade) Problem(today time.Time) string {
	plan := func(p *int64) bool { return p == nil || (*p >= MinPrice && *p <= MaxPrice) }
	switch {
	case !symbolRe.MatchString(t.Symbol):
		return "invalid_symbol"
	case t.Side != Buy && t.Side != Sell:
		return "invalid_side"
	case t.Date.Year() < 2000:
		return "invalid_date"
	case t.Date.After(today):
		return "future_date"
	case t.Price != 0 && (t.Price < MinPrice || t.Price > MaxPrice), t.Price == 0 && t.Side == Sell:
		return "invalid_price"
	case t.Quantity < 1 || t.Quantity > MaxQty:
		return "invalid_quantity"
	case t.Fee < 0 || t.Fee > MaxCharge, t.Tax < 0 || t.Tax > MaxCharge, !plan(t.TakeProfit), !plan(t.StopLoss):
		return "invalid_number"
	case utf8.RuneCountInString(t.Reason) > MaxNote, utf8.RuneCountInString(t.Review) > MaxNote,
		len(t.Tags) > MaxTags,
		slices.ContainsFunc(t.Tags, func(s string) bool { return utf8.RuneCountInString(s) > MaxTagLen }):
		return "too_long"
	case !slices.Contains(Emotions, t.Emotion):
		return "invalid_emotion"
	}
	return ""
}

// ImageType recognizes PNG, JPEG and WebP by their first bytes; "" for anything else.
func ImageType(b []byte) string {
	switch {
	case len(b) >= 8 && string(b[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png"
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "image/webp"
	}
	return ""
}
