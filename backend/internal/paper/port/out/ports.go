// Package out is what virtual trading needs from storage and from the market feature.
package out

import (
	"context"
	"time"

	"stock-analysis/backend/internal/paper/domain"
)

// Account is a user's stored paper account. A user without one has not traded yet.
type Account struct {
	InitialCash int64
	Fills       []domain.Fill // oldest first
}

// Ledger is the account inside one locked transaction.
type Ledger interface {
	// Account opens the account with initialCash when there is none.
	Account(ctx context.Context, initialCash int64) (Account, error)
	Add(ctx context.Context, f domain.Fill) (domain.Fill, error)
}

// Repository stores accounts. Every method is limited to userID.
type Repository interface {
	// Account returns ok=false when the user has not traded since the last reset.
	Account(ctx context.Context, userID string) (a Account, ok bool, err error)
	// WithLedger serializes a user's orders, so two at once cannot spend the same cash.
	WithLedger(ctx context.Context, userID string, fn func(Ledger) error) error
	// Reset removes the account and its fills.
	Reset(ctx context.Context, userID string) error
}

// Session is where the market is now, from the cached exchange calendar.
type Session struct {
	// Matching is true only during continuous matching.
	Matching        bool
	Phase           string
	NextWorkingDate string
}

// Market reads cached market data. It never calls the data provider.
type Market interface {
	Session(ctx context.Context) (Session, error)
	// WorkingDates are the upcoming exchange working days, in order.
	WorkingDates(ctx context.Context) ([]string, error)
	// Last is the latest matched price in VND and its time. ok=false when nothing is cached (the symbol
	// is then queued for tracking). domain.ErrUnknownSymbol when it is not listed.
	Last(ctx context.Context, symbol string) (price int64, at time.Time, ok bool, err error)
}
