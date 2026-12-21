package domain

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Errors of the company profile import. ErrNoData (common.go) means a symbol has no profile.
var (
	ErrCatalogUnavailable = errors.New("symbol list is not loaded yet")
	ErrImportHeader       = errors.New("csv header is not the company header")
	ErrImportUnreadable   = errors.New("file is not readable UTF-8 CSV")
	ErrImportTooManyRows  = errors.New("file has too many rows")
)

// Limits of a profile import and of its cells.
const (
	MaxCompanyRows    = 3000
	MaxSectorRunes    = 80
	MaxPersonRunes    = 120
	MaxPositionRunes  = 80
	MaxListedPeople   = 20
	MaxShareholderSum = 100.01 // percent; a little slack for rounded figures
)

// Leader is one member of the board or management.
type Leader struct {
	Name     string `json:"name"`
	Position string `json:"position"`
}

// Shareholder is one major shareholder and the share of the company it owns, in percent.
type Shareholder struct {
	Name    string  `json:"name"`
	Percent float64 `json:"percent"`
}

// Company is the profile an admin imported for one listed symbol. Nil / empty means unknown.
type Company struct {
	Symbol            string        `json:"symbol"`
	Sector            *string       `json:"sector"`
	SharesOutstanding *int64        `json:"sharesOutstanding"`
	Leaders           []Leader      `json:"leaders"`
	Shareholders      []Shareholder `json:"shareholders"`
	ImportedAt        time.Time     `json:"importedAt"`
}

// CompanySummary is the part of a profile the board needs for every symbol.
type CompanySummary struct {
	Sector *string `json:"sector"`
	Shares *int64  `json:"shares"`
}

// SectorCount is how many symbols have a sector.
type SectorCount struct {
	Sector string
	Count  int
}

// CompanyRowError is one rejected row of a profile file; Line is the line where the row starts.
type CompanyRowError struct {
	Line int
	Code string
}

// CompanyImportInvalid means rows were rejected, so nothing was written. Rows is cut to the first few.
type CompanyImportInvalid struct {
	Rows  []CompanyRowError
	Count int
}

func (e *CompanyImportInvalid) Error() string { return fmt.Sprintf("%d rows rejected", e.Count) }

// CompanyRow is a parsed, rule-checked profile with its line in the file.
type CompanyRow struct {
	Line    int
	Company Company
}

// MarketCap is shares x price x 1000 in VND (board prices are thousand VND). nil when either is unknown.
func MarketCap(shares *int64, price *float64) *float64 {
	if shares == nil || price == nil || *shares <= 0 || *price <= 0 {
		return nil
	}
	v := float64(*shares) * *price * 1000
	if math.IsInf(v, 0) {
		return nil
	}
	return &v
}
