// Package postgres stores saved screener filters on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/screener/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/screener/domain"
	"stock-analysis/backend/internal/screener/port/out"
)

// Repository implements out.Repository.
type Repository struct{ q *sqlc.Queries }

var _ out.Repository = (*Repository)(nil)

// NewRepository returns a repository backed by the pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{q: sqlc.New(pool)} }

// mapErr turns driver errors into domain errors. A malformed id is "not found", like someone else's filter.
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
		return domain.ErrNameTaken
	default:
		return err
	}
}

func toFilter(r sqlc.ScreenerFilter) (domain.Filter, error) {
	f := domain.Filter{ID: r.ID, UserID: r.UserID, Name: r.Name, CreatedAt: r.CreatedAt}
	return f, json.Unmarshal(r.Criteria, &f.Criteria)
}

func (r *Repository) List(ctx context.Context, userID string) ([]domain.Filter, error) {
	rows, err := r.q.ListScreenerFilters(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Filter, len(rows))
	for i, row := range rows {
		if out[i], err = toFilter(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *Repository) Count(ctx context.Context, userID string) (int, error) {
	n, err := r.q.CountScreenerFilters(ctx, userID)
	return int(n), mapErr(err)
}

func (r *Repository) Create(ctx context.Context, f domain.Filter) (domain.Filter, error) {
	b, err := json.Marshal(f.Criteria)
	if err != nil {
		return domain.Filter{}, err
	}
	row, err := r.q.CreateScreenerFilter(ctx, sqlc.CreateScreenerFilterParams{UserID: f.UserID, Name: f.Name, Criteria: b})
	if err != nil {
		return domain.Filter{}, mapErr(err)
	}
	return toFilter(row)
}

func (r *Repository) Delete(ctx context.Context, userID, id string) error {
	n, err := r.q.DeleteScreenerFilter(ctx, sqlc.DeleteScreenerFilterParams{ID: id, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
