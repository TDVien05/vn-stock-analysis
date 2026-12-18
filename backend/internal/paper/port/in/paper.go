// Package in is the use case of virtual trading.
package in

import (
	"context"
	"time"

	"stock-analysis/backend/internal/paper/domain"
	"stock-analysis/backend/internal/paper/port/out"
)

// Holding is a position valued at the latest price, when one is known.
type Holding struct {
	domain.Position
	Last  *int64
	Value *int64
}

// Account is everything the page shows.
type Account struct {
	InitialCash int64
	Cash        int64
	Realized    int64
	// Total is cash plus holdings at market; nil when a holding has no price.
	Total    *int64
	Holdings []Holding
	Fills    []domain.Fill // newest first
	Market   out.Session
}

// UseCase is virtual trading for one signed-in user.
type UseCase interface {
	Account(ctx context.Context, userID string) (Account, error)
	// Order fills at the latest matched price, only during continuous matching.
	Order(ctx context.Context, userID string, o domain.Order) (domain.Fill, error)
	Reset(ctx context.Context, userID string) error
	Now() time.Time
}
