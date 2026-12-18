// Package domain holds market-data entities. No external imports.
package domain

import (
	"errors"
	"regexp"
)

// ErrNoData means nothing has been fetched for the request yet.
var ErrNoData = errors.New("no market data yet")

// ErrNotTracked means the symbol is not in the worker's tracked list (MARKET_SYMBOLS).
var ErrNotTracked = errors.New("symbol is not tracked")

var symbolRe = regexp.MustCompile(`^[A-Z0-9]{1,20}$`)

// ValidSymbol reports whether s looks like a ticker or index name.
func ValidSymbol(s string) bool { return symbolRe.MatchString(s) }

// ErrRateLimited means the provider refused a call because of its rate limit, after the client's own retries.
var ErrRateLimited = errors.New("provider rate limit")
