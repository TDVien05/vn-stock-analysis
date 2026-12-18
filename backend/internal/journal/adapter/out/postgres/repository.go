// Package postgres stores the trading journal on PostgreSQL via sqlc + pgx. Every query is limited to
// one user.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/journal/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/out"
)

// Repository implements out.Repository.
type Repository struct{ pool *pgxpool.Pool }

var _ out.Repository = (*Repository)(nil)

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

func toTrade(r sqlc.JournalTrade) domain.Trade {
	return domain.Trade{
		ID: r.ID, UserID: r.UserID, Symbol: r.Symbol, Side: r.Side, Date: r.TradeDate, Price: r.Price,
		Quantity: r.Quantity, Fee: r.Fee, Tax: r.Tax, Reason: r.Reason, TakeProfit: r.TakeProfit,
		StopLoss: r.StopLoss, Emotion: r.Emotion, Tags: r.Tags, Review: r.Review,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func toImage(r sqlc.JournalImage) domain.Image {
	return domain.Image{ID: r.ID, TradeID: r.TradeID, ObjectKey: r.ObjectKey, ContentType: r.ContentType,
		Size: r.SizeBytes, CreatedAt: r.CreatedAt}
}

func trades(ctx context.Context, q *sqlc.Queries, userID string) ([]domain.Trade, error) {
	rows, err := q.ListTrades(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Trade, len(rows))
	for i, r := range rows {
		out[i] = toTrade(r)
	}
	return out, nil
}

// Trades implements out.Repository.
func (r *Repository) Trades(ctx context.Context, userID string) ([]domain.Trade, error) {
	q := sqlc.New(r.pool)
	list, err := trades(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	images, err := q.ListImages(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	byTrade := map[string][]domain.Image{}
	for _, i := range images {
		byTrade[i.TradeID] = append(byTrade[i.TradeID], toImage(i))
	}
	for i := range list {
		list[i].Images = byTrade[list[i].ID]
	}
	return list, nil
}

// WithLedger implements out.Repository: one transaction, serialized per user by an advisory lock.
func (r *Repository) WithLedger(ctx context.Context, userID string, fn func(out.Ledger) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := q.LockJournal(ctx, userID); err != nil {
			return mapErr(err)
		}
		return fn(ledger{q: q, userID: userID})
	})
}

// Image implements out.Repository.
func (r *Repository) Image(ctx context.Context, userID, tradeID, imageID string) (domain.Image, error) {
	row, err := sqlc.New(r.pool).GetImage(ctx, sqlc.GetImageParams{UserID: userID, TradeID: tradeID, ID: imageID})
	if err != nil {
		return domain.Image{}, mapErr(err)
	}
	return toImage(row), nil
}

// DeleteImage implements out.Repository.
func (r *Repository) DeleteImage(ctx context.Context, userID, tradeID, imageID string) error {
	n, err := sqlc.New(r.pool).DeleteImage(ctx, sqlc.DeleteImageParams{UserID: userID, TradeID: tradeID, ID: imageID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type ledger struct {
	q      *sqlc.Queries
	userID string
}

func (l ledger) Trades(ctx context.Context) ([]domain.Trade, error) {
	return trades(ctx, l.q, l.userID)
}

func tags(t []string) []string {
	if t == nil {
		return []string{}
	}
	return t
}

func (l ledger) Insert(ctx context.Context, t domain.Trade) (domain.Trade, error) {
	row, err := l.q.InsertTrade(ctx, sqlc.InsertTradeParams{
		UserID: l.userID, Symbol: t.Symbol, Side: t.Side, TradeDate: t.Date, Price: t.Price, Quantity: t.Quantity,
		Fee: t.Fee, Tax: t.Tax, Reason: t.Reason, TakeProfit: t.TakeProfit, StopLoss: t.StopLoss,
		Emotion: t.Emotion, Tags: tags(t.Tags), Review: t.Review,
	})
	if err != nil {
		return domain.Trade{}, mapErr(err)
	}
	return toTrade(row), nil
}

func (l ledger) Update(ctx context.Context, t domain.Trade) (domain.Trade, error) {
	row, err := l.q.UpdateTrade(ctx, sqlc.UpdateTradeParams{
		ID: t.ID, UserID: l.userID, Symbol: t.Symbol, Side: t.Side, TradeDate: t.Date, Price: t.Price,
		Quantity: t.Quantity, Fee: t.Fee, Tax: t.Tax, Reason: t.Reason, TakeProfit: t.TakeProfit,
		StopLoss: t.StopLoss, Emotion: t.Emotion, Tags: tags(t.Tags), Review: t.Review,
	})
	if err != nil {
		return domain.Trade{}, mapErr(err)
	}
	return toTrade(row), nil
}

func (l ledger) Delete(ctx context.Context, id string) error {
	n, err := l.q.DeleteTrade(ctx, sqlc.DeleteTradeParams{ID: id, UserID: l.userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (l ledger) AddImage(ctx context.Context, img domain.Image) (domain.Image, error) {
	row, err := l.q.InsertImage(ctx, sqlc.InsertImageParams{
		UserID: l.userID, ID: img.TradeID, ObjectKey: img.ObjectKey, ContentType: img.ContentType, SizeBytes: img.Size,
	})
	if err != nil {
		return domain.Image{}, mapErr(err)
	}
	return toImage(row), nil
}
