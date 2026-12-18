// Package postgres stores alerts and notifications on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/alert/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/alert/domain"
	"stock-analysis/backend/internal/alert/port/out"
)

// Repository implements out.Repository.
type Repository struct{ q *sqlc.Queries }

var _ out.Repository = (*Repository)(nil)

// NewRepository returns a repository backed by the pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{q: sqlc.New(pool)} }

// mapErr turns driver errors into domain errors. A malformed id is "not found", like someone else's alert.
func mapErr(err error) error {
	var pg *pgconn.PgError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case errors.As(err, &pg) && pg.Code == "22P02": // invalid_text_representation
		return domain.ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505": // unique_violation
		return domain.ErrDuplicate
	default:
		return err
	}
}

func toAlert(a sqlc.Alert) domain.Alert {
	return domain.Alert{
		ID: a.ID, UserID: a.UserID, Symbol: a.Symbol, Kind: domain.Kind(a.Kind), Threshold: a.Threshold,
		Email: a.Email, Locale: a.Locale, Active: a.Active, ArmedAt: a.ArmedAt,
		LastTriggeredAt: a.LastTriggeredAt, CreatedAt: a.CreatedAt,
	}
}

func toAlerts(rows []sqlc.Alert, err error) ([]domain.Alert, error) {
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Alert, len(rows))
	for i, r := range rows {
		out[i] = toAlert(r)
	}
	return out, nil
}

func toNotification(n sqlc.Notification) domain.Notification {
	return domain.Notification{
		ID: n.ID, UserID: n.UserID, Kind: domain.Kind(n.Kind), Symbol: n.Symbol, Ref: n.Ref, Threshold: n.Threshold,
		Value: n.Value, Title: n.Title, URL: n.Url, Locale: n.Locale, EmailState: n.EmailState,
		EmailTries: int(n.EmailTries), CreatedAt: n.CreatedAt, ReadAt: n.ReadAt,
	}
}

func toNotifications(rows []sqlc.Notification, err error) ([]domain.Notification, error) {
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Notification, len(rows))
	for i, r := range rows {
		out[i] = toNotification(r)
	}
	return out, nil
}

func (r *Repository) List(ctx context.Context, userID string) ([]domain.Alert, error) {
	return toAlerts(r.q.ListAlerts(ctx, userID))
}

func (r *Repository) Get(ctx context.Context, userID, id string) (domain.Alert, error) {
	a, err := r.q.GetAlert(ctx, sqlc.GetAlertParams{ID: id, UserID: userID})
	if err != nil {
		return domain.Alert{}, mapErr(err)
	}
	return toAlert(a), nil
}

func (r *Repository) Count(ctx context.Context, userID string) (int, error) {
	n, err := r.q.CountAlerts(ctx, userID)
	return int(n), mapErr(err)
}

func (r *Repository) Create(ctx context.Context, a domain.Alert) (domain.Alert, error) {
	row, err := r.q.CreateAlert(ctx, sqlc.CreateAlertParams{
		UserID: a.UserID, Symbol: a.Symbol, Kind: string(a.Kind), Threshold: a.Threshold, Email: a.Email, Locale: a.Locale,
	})
	if err != nil {
		return domain.Alert{}, mapErr(err)
	}
	return toAlert(row), nil
}

func (r *Repository) Update(ctx context.Context, userID, id string, p domain.Patch) (domain.Alert, error) {
	row, err := r.q.UpdateAlert(ctx, sqlc.UpdateAlertParams{
		ID: id, UserID: userID, Threshold: p.Threshold, Active: p.Active, Email: p.Email,
	})
	if err != nil {
		return domain.Alert{}, mapErr(err)
	}
	return toAlert(row), nil
}

func (r *Repository) Delete(ctx context.Context, userID, id string) error {
	n, err := r.q.DeleteAlert(ctx, sqlc.DeleteAlertParams{ID: id, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) ActiveMarketAlerts(ctx context.Context) ([]domain.Alert, error) {
	return toAlerts(r.q.ListActiveMarketAlerts(ctx))
}

func (r *Repository) ActiveNewsAlerts(ctx context.Context) ([]domain.Alert, error) {
	return toAlerts(r.q.ListActiveNewsAlerts(ctx))
}

func (r *Repository) AlertedCounts(ctx context.Context) ([]domain.SymbolCount, error) {
	rows, err := r.q.AlertedSymbols(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SymbolCount, len(rows))
	for i, row := range rows {
		out[i] = domain.SymbolCount{Symbol: row.Symbol, Users: int(row.Users)}
	}
	return out, nil
}

func (r *Repository) Fire(ctx context.Context, f domain.Fire) (bool, error) {
	n, err := r.q.FireAlert(ctx, sqlc.FireAlertParams{
		ID: f.Alert.ID, Threshold: f.Alert.Threshold, ArmedAt: f.Alert.ArmedAt,
		Ref: f.Ref, Value: f.Value, Title: f.Title, Url: f.URL,
	})
	return n > 0, mapErr(err)
}

func (r *Repository) ClaimEmails(ctx context.Context, since time.Time, max int) ([]domain.Notification, error) {
	return toNotifications(r.q.ClaimEmails(ctx, sqlc.ClaimEmailsParams{Since: since, MaxRows: int32(max)}))
}

func (r *Repository) FinishEmail(ctx context.Context, id, state string) error {
	return r.q.FinishEmail(ctx, sqlc.FinishEmailParams{ID: id, State: state})
}

func (r *Repository) Notifications(ctx context.Context, userID string, limit int) ([]domain.Notification, error) {
	return toNotifications(r.q.ListNotifications(ctx, sqlc.ListNotificationsParams{UserID: userID, Limit: int32(limit)}))
}

func (r *Repository) UnreadCount(ctx context.Context, userID string) (int, error) {
	n, err := r.q.CountUnreadNotifications(ctx, userID)
	return int(n), mapErr(err)
}

func (r *Repository) MarkRead(ctx context.Context, userID string, upTo time.Time) error {
	return mapErr(r.q.MarkNotificationsRead(ctx, sqlc.MarkNotificationsReadParams{UserID: userID, CreatedAt: upTo}))
}
