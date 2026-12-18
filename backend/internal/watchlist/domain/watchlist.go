// Package domain holds the watchlist entities and rules. No external imports.
package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Errors the use cases return. The HTTP adapter maps them to status codes.
var (
	ErrNotFound           = errors.New("watchlist not found") // also for lists that belong to someone else
	ErrNameTaken          = errors.New("watchlist name already used")
	ErrInvalidName        = errors.New("invalid watchlist name")
	ErrInvalidSymbol      = errors.New("invalid symbol")
	ErrUnknownSymbol      = errors.New("symbol is not listed")
	ErrTooManyLists       = errors.New("too many watchlists")
	ErrTooManyItems       = errors.New("too many symbols in the watchlist")
	ErrCatalogUnavailable = errors.New("symbol listing not available yet")
)

// MaxNameLen is the longest list name, in characters.
const MaxNameLen = 50

// Item is one symbol in a list.
type Item struct {
	Symbol  string
	AddedAt time.Time
}

// Watchlist is a named list of symbols owned by one user.
type Watchlist struct {
	ID        string
	UserID    string
	Name      string
	Items     []Item
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Has reports whether the list already holds the symbol.
func (w Watchlist) Has(symbol string) bool {
	for _, it := range w.Items {
		if it.Symbol == symbol {
			return true
		}
	}
	return false
}

// WatchedCount is how many distinct users watch a symbol.
type WatchedCount struct {
	Symbol   string
	Watchers int
}

// NormalizeName trims and collapses spaces, and checks the length.
func NormalizeName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if n := utf8.RuneCountInString(s); n == 0 || n > MaxNameLen {
		return "", ErrInvalidName
	}
	return s, nil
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
