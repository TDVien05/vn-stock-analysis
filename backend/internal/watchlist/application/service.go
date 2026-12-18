// Package application holds the watchlist use cases.
package application

import (
	"context"
	"errors"
	"log/slog"

	"stock-analysis/backend/internal/watchlist/domain"
	"stock-analysis/backend/internal/watchlist/port/in"
	"stock-analysis/backend/internal/watchlist/port/out"
)

// Limits bound what one user can hold, so nobody can take every realtime slot.
type Limits struct {
	MaxLists int
	MaxItems int // per list
}

// Service implements in.UseCase.
type Service struct {
	repo   out.Repository
	dir    out.SymbolDirectory
	pub    out.WatchedPublisher
	limits Limits
	log    *slog.Logger
}

var _ in.UseCase = (*Service)(nil)

// NewService wires the use cases.
func NewService(repo out.Repository, dir out.SymbolDirectory, pub out.WatchedPublisher, limits Limits, log *slog.Logger) *Service {
	return &Service{repo: repo, dir: dir, pub: pub, limits: limits, log: log}
}

// Reconcile rebuilds the watched-symbol set from the database and publishes it. It runs after every
// change that can alter the set, and on a timer, so a missed publish heals itself.
func (s *Service) Reconcile(ctx context.Context) error {
	counts, err := s.repo.WatchedCounts(ctx)
	if err != nil {
		return err
	}
	return s.pub.Publish(ctx, counts)
}

func (s *Service) publish(ctx context.Context) {
	if err := s.Reconcile(ctx); err != nil {
		s.log.Error("publish watched symbols failed", "err", err) // the periodic reconcile retries
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]domain.Watchlist, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Create(ctx context.Context, userID, name string) (domain.Watchlist, error) {
	name, err := domain.NormalizeName(name)
	if err != nil {
		return domain.Watchlist{}, err
	}
	n, err := s.repo.CountLists(ctx, userID)
	if err != nil {
		return domain.Watchlist{}, err
	}
	if n >= s.limits.MaxLists {
		return domain.Watchlist{}, domain.ErrTooManyLists
	}
	return s.repo.Create(ctx, userID, name)
}

func (s *Service) Rename(ctx context.Context, userID, id, name string) (domain.Watchlist, error) {
	name, err := domain.NormalizeName(name)
	if err != nil {
		return domain.Watchlist{}, err
	}
	if _, err := s.repo.Rename(ctx, userID, id, name); err != nil {
		return domain.Watchlist{}, err
	}
	return s.repo.Get(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return err
	}
	s.publish(ctx)
	return nil
}

func (s *Service) AddSymbol(ctx context.Context, userID, id, symbol string) (domain.Watchlist, error) {
	symbol, err := domain.NormalizeSymbol(symbol)
	if err != nil {
		return domain.Watchlist{}, err
	}
	list, err := s.repo.Get(ctx, userID, id) // 404 for someone else's list before anything else
	if err != nil {
		return domain.Watchlist{}, err
	}
	if list.Has(symbol) {
		return list, nil // adding twice is not an error
	}
	if len(list.Items) >= s.limits.MaxItems {
		return domain.Watchlist{}, domain.ErrTooManyItems
	}
	ok, err := s.dir.Exists(ctx, symbol)
	if err != nil {
		return domain.Watchlist{}, err
	}
	if !ok {
		return domain.Watchlist{}, domain.ErrUnknownSymbol
	}
	if _, err := s.repo.AddItem(ctx, userID, id, symbol); err != nil {
		return domain.Watchlist{}, err
	}
	s.publish(ctx)
	return s.repo.Get(ctx, userID, id)
}

func (s *Service) RemoveSymbol(ctx context.Context, userID, id, symbol string) (domain.Watchlist, error) {
	symbol, err := domain.NormalizeSymbol(symbol)
	if err != nil {
		return domain.Watchlist{}, err
	}
	if _, err := s.repo.Get(ctx, userID, id); err != nil {
		return domain.Watchlist{}, err
	}
	if _, err := s.repo.RemoveItem(ctx, userID, id, symbol); err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Watchlist{}, err
	}
	s.publish(ctx)
	return s.repo.Get(ctx, userID, id)
}
