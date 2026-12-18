package domain

import ()

// CatalogFilter selects symbols from the full listing. Zero values mean "any".
type CatalogFilter struct {
	Query    string // matches symbol, short name or company name, ignoring case and Vietnamese accents
	MarketID string // STO (HOSE), STX (HNX), UPX (UPCOM)
	GroupID  string // ST (stock), EF (ETF)
	Index    string // e.g. VN30
	Page     int    // starts at 1
	PageSize int
}

// CatalogPage is one page of search results.
type CatalogPage struct {
	Items    []Instrument
	Total    int
	Page     int
	PageSize int
}
