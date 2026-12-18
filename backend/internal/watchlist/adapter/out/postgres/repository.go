// Package postgres stores watchlists on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/watchlist/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/watchlist/domain"
	"stock-analysis/backend/internal/watchlist/port/out"
)

// Repository implements out.Repository.
type Repository struct{ q *sqlc.Queries }

var _ out.Repository = (*Repository)(nil)

// NewRepository returns a repository backed by the pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{q: sqlc.New(pool)} }

// mapErr turns driver errors into domain errors. A malformed id is "not found", like someone else's list.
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

func (r *Repository) List(ctx context.Context, userID string) ([]domain.Watchlist, error) {
	lists, err := r.q.ListWatchlists(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	items, err := r.q.ListWatchlistItems(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	byList := map[string][]domain.Item{}
	for _, it := range items {
		byList[it.WatchlistID] = append(byList[it.WatchlistID], domain.Item{Symbol: it.Symbol, AddedAt: it.AddedAt})
	}
	out := make([]domain.Watchlist, len(lists))
	for i, l := range lists {
		out[i] = toDomain(l)
		out[i].Items = byList[l.ID]
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, userID, id string) (domain.Watchlist, error) {
	l, err := r.q.GetWatchlist(ctx, sqlc.GetWatchlistParams{ID: id, UserID: userID})
	if err != nil {
		return domain.Watchlist{}, mapErr(err)
	}
	// Items of one list the user owns (ownership was checked above).
	all, err := r.q.ListWatchlistItems(ctx, userID)
	if err != nil {
		return domain.Watchlist{}, mapErr(err)
	}
	w := toDomain(l)
	for _, it := range all {
		if it.WatchlistID == l.ID {
			w.Items = append(w.Items, domain.Item{Symbol: it.Symbol, AddedAt: it.AddedAt})
		}
	}
	return w, nil
}

func (r *Repository) Create(ctx context.Context, userID, name string) (domain.Watchlist, error) {
	l, err := r.q.CreateWatchlist(ctx, sqlc.CreateWatchlistParams{UserID: userID, Name: name})
	if err != nil {
		return domain.Watchlist{}, mapErr(err)
	}
	return toDomain(l), nil
}

func (r *Repository) Rename(ctx context.Context, userID, id, name string) (domain.Watchlist, error) {
	l, err := r.q.RenameWatchlist(ctx, sqlc.RenameWatchlistParams{ID: id, UserID: userID, Name: name})
	if err != nil {
		return domain.Watchlist{}, mapErr(err)
	}
	return toDomain(l), nil
}

func (r *Repository) Delete(ctx context.Context, userID, id string) error {
	n, err := r.q.DeleteWatchlist(ctx, sqlc.DeleteWatchlistParams{ID: id, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) CountLists(ctx context.Context, userID string) (int, error) {
	n, err := r.q.CountWatchlists(ctx, userID)
	return int(n), mapErr(err)
}

func (r *Repository) AddItem(ctx context.Context, userID, id, symbol string) (bool, error) {
	n, err := r.q.AddWatchlistItem(ctx, sqlc.AddWatchlistItemParams{Symbol: symbol, WatchlistID: id, UserID: userID})
	return n > 0, mapErr(err)
}

func (r *Repository) RemoveItem(ctx context.Context, userID, id, symbol string) (bool, error) {
	n, err := r.q.RemoveWatchlistItem(ctx, sqlc.RemoveWatchlistItemParams{ID: id, UserID: userID, Symbol: symbol})
	return n > 0, mapErr(err)
}

func (r *Repository) WatchedCounts(ctx context.Context) ([]domain.WatchedCount, error) {
	rows, err := r.q.WatchedSymbolCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.WatchedCount, len(rows))
	for i, row := range rows {
		out[i] = domain.WatchedCount{Symbol: row.Symbol, Watchers: int(row.Watchers)}
	}
	return out, nil
}

func toDomain(l sqlc.Watchlist) domain.Watchlist {
	return domain.Watchlist{ID: l.ID, UserID: l.UserID, Name: l.Name, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt}
}
