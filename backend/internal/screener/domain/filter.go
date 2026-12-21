// Package domain holds the saved screener filters and their validation. No external imports.
// Units follow the market board: price in thousand VND, change in percent, volume in shares, value in VND.
package domain

import (
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Errors the use cases return. The HTTP adapter maps them to status codes.
var (
	ErrNotFound        = errors.New("filter not found") // also for filters that belong to someone else
	ErrInvalidName     = errors.New("name must be 1-60 characters")
	ErrInvalidCriteria = errors.New("invalid criteria")
	ErrNameTaken       = errors.New("a filter with this name already exists")
	ErrTooManyFilters  = errors.New("too many filters")
)

// MaxNameLen is the longest filter name, in characters.
const MaxNameLen = 60

// MaxSectorLen is the longest sector name, in characters.
const MaxSectorLen = 80

// Criteria is what the board is filtered by. Empty / nil means "any"; at least one must be set.
type Criteria struct {
	MarketID  string   `json:"marketId,omitempty"` // STO, STX, UPX
	GroupID   string   `json:"groupId,omitempty"`  // ST, EF
	Index     string   `json:"index,omitempty"`    // VN30, VN100, HNX30...
	MinPrice  *float64 `json:"minPrice,omitempty"`
	MaxPrice  *float64 `json:"maxPrice,omitempty"`
	MinChange *float64 `json:"minChange,omitempty"`
	MaxChange *float64 `json:"maxChange,omitempty"`
	MinVolume *float64 `json:"minVolume,omitempty"`
	MinValue  *float64 `json:"minValue,omitempty"`
	Sector    string   `json:"sector,omitempty"` // exact name from the imported company profiles
	MinCap    *float64 `json:"minCap,omitempty"` // market cap, VND
	MaxCap    *float64 `json:"maxCap,omitempty"`
}

// Filter is one saved filter of one user.
type Filter struct {
	ID        string
	UserID    string
	Name      string
	Criteria  Criteria
	CreatedAt time.Time
}

var indexRe = regexp.MustCompile(`^[A-Z0-9]{1,20}$`)

// NormalizeName trims the name and checks its length.
func NormalizeName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > MaxNameLen {
		return "", ErrInvalidName
	}
	return s, nil
}

// Normalize upper-cases the enums and checks them, the numbers and the ranges. The same rules as the
// board query (the market feature owns them; features do not import each other).
func (c Criteria) Normalize() (Criteria, error) {
	c.MarketID, c.GroupID, c.Index = strings.ToUpper(strings.TrimSpace(c.MarketID)),
		strings.ToUpper(strings.TrimSpace(c.GroupID)), strings.ToUpper(strings.TrimSpace(c.Index))
	if c.MarketID != "" && !slices.Contains([]string{"STO", "STX", "UPX"}, c.MarketID) ||
		c.GroupID != "" && !slices.Contains([]string{"ST", "EF"}, c.GroupID) ||
		c.Index != "" && !indexRe.MatchString(c.Index) {
		return Criteria{}, ErrInvalidCriteria
	}
	c.Sector = strings.TrimSpace(c.Sector)
	if utf8.RuneCountInString(c.Sector) > MaxSectorLen {
		return Criteria{}, ErrInvalidCriteria
	}
	set := c.MarketID != "" || c.GroupID != "" || c.Index != "" || c.Sector != ""
	for _, p := range []*float64{c.MinPrice, c.MaxPrice, c.MinChange, c.MaxChange, c.MinVolume, c.MinValue, c.MinCap, c.MaxCap} {
		if p == nil {
			continue
		}
		if math.IsNaN(*p) || math.IsInf(*p, 0) {
			return Criteria{}, ErrInvalidCriteria
		}
		set = true
	}
	if !set || above(c.MinPrice, c.MaxPrice) || above(c.MinChange, c.MaxChange) || above(c.MinCap, c.MaxCap) {
		return Criteria{}, ErrInvalidCriteria
	}
	return c, nil
}

func above(lo, hi *float64) bool { return lo != nil && hi != nil && *lo > *hi }
