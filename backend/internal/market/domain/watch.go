package domain

import ()

// WatchedSymbol is a symbol that at least one user keeps in a watchlist.
type WatchedSymbol struct {
	Symbol   string
	Watchers int // distinct users watching it
}
