// Package in holds the alert use cases the HTTP adapter calls.
package in

import (
	"context"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

// UseCase manages the alerts and notifications of one user. Every method takes the caller's userID and
// can only see that user's data; anything else is domain.ErrNotFound.
type UseCase interface {
	List(ctx context.Context, userID string) ([]domain.Alert, error)
	Create(ctx context.Context, userID, symbol string, kind domain.Kind, threshold float64, email bool, locale string) (domain.Alert, error)
	Update(ctx context.Context, userID, id string, p domain.Patch) (domain.Alert, error)
	Delete(ctx context.Context, userID, id string) error
	// Notifications returns the newest ones and the unread count.
	Notifications(ctx context.Context, userID string) ([]domain.Notification, int, error)
	// MarkRead marks the notifications created at or before upTo.
	MarkRead(ctx context.Context, userID string, upTo time.Time) error
}
