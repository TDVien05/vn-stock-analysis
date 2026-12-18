// Package application runs virtual trading.
package application

import (
	"context"
	"slices"
	"time"

	"stock-analysis/backend/internal/paper/domain"
	"stock-analysis/backend/internal/paper/port/in"
	"stock-analysis/backend/internal/paper/port/out"
)

// Settings are the limits from config.
type Settings struct {
	InitialCash int64
	MaxOrders   int
	// MaxPriceAge is how old the last match may be for an order to fill at it.
	MaxPriceAge time.Duration
}

// Service implements in.UseCase.
type Service struct {
	repo   out.Repository
	market out.Market
	cfg    Settings
	now    func() time.Time
}

var _ in.UseCase = (*Service)(nil)

// NewService builds the service; now is nil outside tests.
func NewService(repo out.Repository, market out.Market, cfg Settings, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, market: market, cfg: cfg, now: now}
}

// Now is the service clock.
func (s *Service) Now() time.Time { return s.now() }

// Account implements in.UseCase.
func (s *Service) Account(ctx context.Context, userID string) (in.Account, error) {
	a, ok, err := s.repo.Account(ctx, userID)
	if err != nil {
		return in.Account{}, err
	}
	if !ok {
		a.InitialCash = s.cfg.InitialCash
	}
	session, err := s.market.Session(ctx)
	if err != nil {
		return in.Account{}, err
	}
	book := domain.Replay(a.InitialCash, a.Fills, s.now())
	res := in.Account{InitialCash: a.InitialCash, Cash: book.Cash, Realized: book.Realized, Market: session,
		Holdings: []in.Holding{}, Fills: book.Fills}
	slices.Reverse(res.Fills)
	total, priced := book.Cash, true
	for _, p := range book.Positions {
		h := in.Holding{Position: p}
		price, _, ok, err := s.market.Last(ctx, p.Symbol)
		if err == nil && ok {
			value := price * p.Quantity
			h.Last, h.Value = &price, &value
			total += value
		} else {
			priced = false // a delisted or uncached symbol: show a dash, not a guess
		}
		res.Holdings = append(res.Holdings, h)
	}
	if priced {
		res.Total = &total
	}
	return res, nil
}

// Order implements in.UseCase.
func (s *Service) Order(ctx context.Context, userID string, o domain.Order) (domain.Fill, error) {
	if err := o.Normalize(); err != nil {
		return domain.Fill{}, err
	}
	session, err := s.market.Session(ctx)
	if err != nil {
		return domain.Fill{}, err
	}
	if !session.Matching {
		return domain.Fill{}, domain.ErrMarketClosed
	}
	price, at, ok, err := s.market.Last(ctx, o.Symbol)
	if err != nil {
		return domain.Fill{}, err
	}
	now := s.now()
	today := now.In(domain.Zone).Format("2006-01-02")
	if !ok || price <= 0 || at.In(domain.Zone).Format("2006-01-02") != today || now.Sub(at) > s.cfg.MaxPriceAge {
		return domain.Fill{}, domain.ErrPriceUnavailable
	}

	fill := domain.Fill{Symbol: o.Symbol, Side: o.Side, Quantity: o.Quantity, Price: price, FilledAt: now}
	fill.Fee, fill.Tax = domain.Charges(o.Side, price, o.Quantity)
	if o.Side == domain.Buy {
		days, err := s.market.WorkingDates(ctx)
		if err != nil {
			return domain.Fill{}, err
		}
		arrive, err := domain.SellableFrom(today, days)
		if err != nil {
			return domain.Fill{}, err
		}
		fill.SellableAt = &arrive
	}
	err = s.repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		a, err := l.Account(ctx, s.cfg.InitialCash)
		if err != nil {
			return err
		}
		if len(a.Fills) >= s.cfg.MaxOrders {
			return domain.ErrTooManyOrders
		}
		if err := domain.Replay(a.InitialCash, a.Fills, now).Check(o, price); err != nil {
			return err
		}
		fill, err = l.Add(ctx, fill)
		return err
	})
	if err != nil {
		return domain.Fill{}, err
	}
	return fill, nil
}

// Reset implements in.UseCase.
func (s *Service) Reset(ctx context.Context, userID string) error { return s.repo.Reset(ctx, userID) }
