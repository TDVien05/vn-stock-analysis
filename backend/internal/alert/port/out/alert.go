// Package out holds what the alert use cases need from the outside.
package out

import (
	"context"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

// Repository stores alerts and notifications. Every per-user method filters by userID.
type Repository interface {
	List(ctx context.Context, userID string) ([]domain.Alert, error)
	Get(ctx context.Context, userID, id string) (domain.Alert, error) // domain.ErrNotFound
	Count(ctx context.Context, userID string) (int, error)
	Create(ctx context.Context, a domain.Alert) (domain.Alert, error) // domain.ErrDuplicate
	// Update applies the patch; a changed threshold or a re-arm sets armed_at to now and active.
	Update(ctx context.Context, userID, id string, p domain.Patch) (domain.Alert, error)
	Delete(ctx context.Context, userID, id string) error

	// The methods below cover all users and only feed the background jobs.
	ActiveMarketAlerts(ctx context.Context) ([]domain.Alert, error) // price and volume
	ActiveNewsAlerts(ctx context.Context) ([]domain.Alert, error)
	AlertedCounts(ctx context.Context) ([]domain.SymbolCount, error)
	// Fire atomically turns the alert into a notification; false when it did not fire (changed,
	// already inactive, or this ref was notified before).
	Fire(ctx context.Context, f domain.Fire) (bool, error)
	// ClaimEmails marks up to max pending emails created after since as sending and returns them.
	ClaimEmails(ctx context.Context, since time.Time, max int) ([]domain.Notification, error)
	// FinishEmail sets the state of a claimed email: sent, pending (retry) or failed.
	FinishEmail(ctx context.Context, id, state string) error

	Notifications(ctx context.Context, userID string, limit int) ([]domain.Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID string, upTo time.Time) error
}

// SymbolDirectory tells whether a symbol is listed.
type SymbolDirectory interface {
	// Exists returns domain.ErrCatalogUnavailable while the listing is not loaded yet.
	Exists(ctx context.Context, symbol string) (bool, error)
}

// Market reads what the market worker cached; it never calls the data provider.
type Market interface {
	Quote(ctx context.Context, symbol string) (domain.Quote, bool)
	// DailyVolumes returns completed and current daily bars, ascending by day.
	DailyVolumes(ctx context.Context, symbol string) ([]domain.DayVolume, error)
}

// News finds important recent articles about a symbol. It returns domain.ErrNewsUnavailable when search
// is not configured or out of quota.
type News interface {
	Important(ctx context.Context, symbol string) ([]domain.Article, error)
}

// Contacts finds where to send a user's email.
type Contacts interface {
	Email(ctx context.Context, userID string) (string, error)
}

// Mailer sends plain text email.
type Mailer interface {
	Configured() bool
	Send(ctx context.Context, to, subject, body string) error
}

// AlertedPublisher hands the alerted symbols to the market worker, which then tracks them.
type AlertedPublisher interface {
	Publish(ctx context.Context, counts []domain.SymbolCount) error
}
