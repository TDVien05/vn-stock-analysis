// Package postgres stores paper accounts via sqlc + pgx. Every query is limited to one user.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/paper/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/paper/domain"
	"stock-analysis/backend/internal/paper/port/out"
)

// Repository implements out.Repository.
type Repository struct{ pool *pgxpool.Pool }

var _ out.Repository = (*Repository)(nil)

// NewRepository returns a repository backed by the pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func toFill(r sqlc.PaperFill) domain.Fill {
	return domain.Fill{ID: r.ID, Symbol: r.Symbol, Side: r.Side, Quantity: r.Quantity, Price: r.Price,
		Fee: r.Fee, Tax: r.Tax, FilledAt: r.FilledAt, SellableAt: r.SellableAt}
}

func account(ctx context.Context, q *sqlc.Queries, userID string) (out.Account, bool, error) {
	a, err := q.GetPaperAccount(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out.Account{}, false, nil
	}
	if err != nil {
		return out.Account{}, false, err
	}
	rows, err := q.ListPaperFills(ctx, userID)
	if err != nil {
		return out.Account{}, false, err
	}
	res := out.Account{InitialCash: a.InitialCash, Fills: make([]domain.Fill, len(rows))}
	for i, r := range rows {
		res.Fills[i] = toFill(r)
	}
	return res, true, nil
}

// Account implements out.Repository.
func (r *Repository) Account(ctx context.Context, userID string) (out.Account, bool, error) {
	return account(ctx, sqlc.New(r.pool), userID)
}

// WithLedger implements out.Repository: one transaction, serialized per user by an advisory lock.
func (r *Repository) WithLedger(ctx context.Context, userID string, fn func(out.Ledger) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := q.LockPaper(ctx, userID); err != nil {
			return err
		}
		return fn(ledger{q: q, userID: userID})
	})
}

// Reset implements out.Repository. It takes the same lock, so it cannot run between a check and a fill.
func (r *Repository) Reset(ctx context.Context, userID string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := q.LockPaper(ctx, userID); err != nil {
			return err
		}
		return q.DeletePaperAccount(ctx, userID)
	})
}

type ledger struct {
	q      *sqlc.Queries
	userID string
}

// Account implements out.Ledger.
func (l ledger) Account(ctx context.Context, initialCash int64) (out.Account, error) {
	if err := l.q.OpenPaperAccount(ctx, sqlc.OpenPaperAccountParams{UserID: l.userID, InitialCash: initialCash}); err != nil {
		return out.Account{}, err
	}
	a, _, err := account(ctx, l.q, l.userID)
	return a, err
}

// Add implements out.Ledger.
func (l ledger) Add(ctx context.Context, f domain.Fill) (domain.Fill, error) {
	row, err := l.q.InsertPaperFill(ctx, sqlc.InsertPaperFillParams{
		UserID: l.userID, Symbol: f.Symbol, Side: f.Side, Quantity: f.Quantity, Price: f.Price,
		Fee: f.Fee, Tax: f.Tax, FilledAt: f.FilledAt, SellableAt: f.SellableAt,
	})
	if err != nil {
		return domain.Fill{}, err
	}
	return toFill(row), nil
}
