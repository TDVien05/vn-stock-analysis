// Package application holds the screener use cases.
package application

import (
	"context"

	"stock-analysis/backend/internal/screener/domain"
	"stock-analysis/backend/internal/screener/port/in"
	"stock-analysis/backend/internal/screener/port/out"
)

// Service implements in.UseCase.
type Service struct {
	repo out.Repository
	max  int // filters per user
}

var _ in.UseCase = (*Service)(nil)

// NewService wires the use cases; max is the per-user limit.
func NewService(repo out.Repository, max int) *Service { return &Service{repo: repo, max: max} }

func (s *Service) List(ctx context.Context, userID string) ([]domain.Filter, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Create(ctx context.Context, userID, name string, c domain.Criteria) (domain.Filter, error) {
	name, err := domain.NormalizeName(name)
	if err != nil {
		return domain.Filter{}, err
	}
	if c, err = c.Normalize(); err != nil {
		return domain.Filter{}, err
	}
	n, err := s.repo.Count(ctx, userID)
	if err != nil {
		return domain.Filter{}, err
	}
	if n >= s.max {
		return domain.Filter{}, domain.ErrTooManyFilters
	}
	return s.repo.Create(ctx, domain.Filter{UserID: userID, Name: name, Criteria: c})
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}
