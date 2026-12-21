// Package postgres keeps saved insight readings on PostgreSQL via sqlc + pgx. Every query is limited to one user.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/insight/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/out"
)

// Repository implements out.SavedStore.
type Repository struct{ pool *pgxpool.Pool }

var _ out.SavedStore = (*Repository)(nil)

// NewRepository returns a repository backed by the pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// mapErr turns driver errors into domain errors. A malformed id is "not found", like someone else's row.
func mapErr(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case errors.As(err, &pg) && pg.Code == "22P02": // invalid_text_representation
		return domain.ErrNotFound
	default:
		return err
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func toReading(r sqlc.AiInsight) (domain.SavedReading, error) {
	var t domain.Technical
	if err := json.Unmarshal(r.Technical, &t); err != nil {
		return domain.SavedReading{}, err
	}
	return domain.SavedReading{
		ID: r.ID, UserID: r.UserID, Symbol: r.Symbol, Style: domain.Style(r.Style), Margin: r.Margin, Locale: r.Locale,
		Text: r.Text, Model: r.Model, PromptVersion: r.PromptVersion, Sections: r.Sections, Verdict: domain.Verdict(r.Verdict),
		Dropped: int(r.Dropped), Data: domain.DataStatus{State: domain.DataState(r.DataState), SessionDate: r.DataSessionDate},
		Technical: &t, GeneratedAt: r.GeneratedAt, SavedAt: r.CreatedAt,
		ChartKey: deref(r.ChartKey), ChartType: deref(r.ChartType), ChartCapturedAt: r.ChartCapturedAt,
	}, nil
}

// Insert implements out.SavedStore.
func (r *Repository) Insert(ctx context.Context, x domain.SavedReading) (domain.SavedReading, error) {
	tech, err := json.Marshal(x.Technical)
	if err != nil {
		return domain.SavedReading{}, err
	}
	sections := x.Sections
	if sections == nil {
		sections = []string{}
	}
	row, err := sqlc.New(r.pool).InsertInsight(ctx, sqlc.InsertInsightParams{
		UserID: x.UserID, Symbol: x.Symbol, Style: string(x.Style), Margin: x.Margin, Locale: x.Locale, Text: x.Text,
		Model: x.Model, PromptVersion: x.PromptVersion, Sections: sections, Verdict: string(x.Verdict),
		Dropped: int32(x.Dropped), DataState: string(x.Data.State), DataSessionDate: x.Data.SessionDate,
		Technical: tech, GeneratedAt: x.GeneratedAt,
	})
	if err != nil {
		return domain.SavedReading{}, mapErr(err)
	}
	return toReading(row)
}

// Trim implements out.SavedStore.
func (r *Repository) Trim(ctx context.Context, userID string, keep int) ([]string, error) {
	rows, err := sqlc.New(r.pool).TrimInsights(ctx, sqlc.TrimInsightsParams{UserID: userID, Offset: int32(keep)})
	if err != nil {
		return nil, mapErr(err)
	}
	var keys []string
	for _, k := range rows {
		if k != nil {
			keys = append(keys, *k)
		}
	}
	return keys, nil
}

// List implements out.SavedStore.
func (r *Repository) List(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error) {
	rows, err := sqlc.New(r.pool).ListInsights(ctx, sqlc.ListInsightsParams{UserID: userID, Symbol: symbol})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.SavedReading, len(rows))
	for i, row := range rows {
		if out[i], err = toReading(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Get implements out.SavedStore.
func (r *Repository) Get(ctx context.Context, userID, id string) (domain.SavedReading, error) {
	row, err := sqlc.New(r.pool).GetInsight(ctx, sqlc.GetInsightParams{UserID: userID, ID: id})
	if err != nil {
		return domain.SavedReading{}, mapErr(err)
	}
	return toReading(row)
}

// Delete implements out.SavedStore.
func (r *Repository) Delete(ctx context.Context, userID, id string) (string, error) {
	key, err := sqlc.New(r.pool).DeleteInsight(ctx, sqlc.DeleteInsightParams{UserID: userID, ID: id})
	if err != nil {
		return "", mapErr(err)
	}
	return deref(key), nil
}

// SetChart implements out.SavedStore.
func (r *Repository) SetChart(ctx context.Context, userID, id, key, contentType string, at time.Time) (domain.SavedReading, error) {
	row, err := sqlc.New(r.pool).SetInsightChart(ctx, sqlc.SetInsightChartParams{
		UserID: userID, ID: id, ChartKey: &key, ChartType: &contentType, ChartCapturedAt: &at,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return r.Get(ctx, userID, id) // already has a picture (the first one wins), or is gone
	}
	if err != nil {
		return domain.SavedReading{}, mapErr(err)
	}
	return toReading(row)
}
