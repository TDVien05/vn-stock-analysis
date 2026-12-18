// Package application holds the alert use cases and the background passes (evaluate, news, email).
package application

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"stock-analysis/backend/internal/alert/domain"
	"stock-analysis/backend/internal/alert/port/in"
	"stock-analysis/backend/internal/alert/port/out"
)

// Settings bound what the service does.
type Settings struct {
	Max            int    // alerts per user
	NewsMaxSymbols int    // symbols searched per news pass
	AppURL         string // base URL of the web app, for the link in emails
}

// Deps are the ports the service needs.
type Deps struct {
	Repo     out.Repository
	Symbols  out.SymbolDirectory
	Pub      out.AlertedPublisher
	Market   out.Market
	News     out.News
	Contacts out.Contacts
	Mailer   out.Mailer
	Cfg      Settings
	Log      *slog.Logger
	Now      func() time.Time // nil: time.Now
}

// Service implements in.UseCase and runs the background passes.
type Service struct {
	Deps
	mu         sync.Mutex
	newsOffset int
}

var _ in.UseCase = (*Service)(nil)

// NewService wires the use cases.
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{Deps: d}
}

// Reconcile publishes the symbols of active market alerts to the worker. It runs after every change and
// on a timer, so a missed publish heals itself.
func (s *Service) Reconcile(ctx context.Context) error {
	counts, err := s.Repo.AlertedCounts(ctx)
	if err != nil {
		return err
	}
	return s.Pub.Publish(ctx, counts)
}

func (s *Service) publish(ctx context.Context) {
	if err := s.Reconcile(ctx); err != nil {
		s.Log.Error("publish alerted symbols failed", "err", err) // the periodic reconcile retries
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]domain.Alert, error) {
	return s.Repo.List(ctx, userID)
}

func (s *Service) Create(ctx context.Context, userID, symbol string, kind domain.Kind, threshold float64, email bool, locale string) (domain.Alert, error) {
	symbol, err := domain.NormalizeSymbol(symbol)
	if err != nil {
		return domain.Alert{}, err
	}
	if threshold, err = domain.NormalizeThreshold(kind, threshold); err != nil {
		return domain.Alert{}, err
	}
	n, err := s.Repo.Count(ctx, userID)
	if err != nil {
		return domain.Alert{}, err
	}
	if n >= s.Cfg.Max {
		return domain.Alert{}, domain.ErrTooManyAlerts
	}
	ok, err := s.Symbols.Exists(ctx, symbol)
	if err != nil {
		return domain.Alert{}, err
	}
	if !ok {
		return domain.Alert{}, domain.ErrUnknownSymbol
	}
	if s.met(ctx, symbol, kind, threshold) {
		return domain.Alert{}, domain.ErrAlreadyMet
	}
	a, err := s.Repo.Create(ctx, domain.Alert{
		UserID: userID, Symbol: symbol, Kind: kind, Threshold: threshold, Email: email, Locale: domain.NormalizeLocale(locale),
	})
	if err != nil {
		return domain.Alert{}, err
	}
	s.publish(ctx)
	return a, nil
}

// met reports whether a price condition already holds for the last known price.
func (s *Service) met(ctx context.Context, symbol string, kind domain.Kind, threshold float64) bool {
	if !kind.IsPrice() {
		return false
	}
	q, ok := s.Market.Quote(ctx, symbol)
	return ok && q.Last > 0 && domain.PriceMet(kind, threshold, q.Last)
}

func (s *Service) Update(ctx context.Context, userID, id string, p domain.Patch) (domain.Alert, error) {
	cur, err := s.Repo.Get(ctx, userID, id) // 404 for someone else's alert before anything else
	if err != nil {
		return domain.Alert{}, err
	}
	rearm := false
	if p.Threshold != nil {
		v, err := domain.NormalizeThreshold(cur.Kind, *p.Threshold)
		if err != nil {
			return domain.Alert{}, err
		}
		if cur.Kind == domain.News {
			p.Threshold = nil // news has no threshold
		} else {
			p.Threshold = &v
			rearm = v != cur.Threshold
		}
	}
	rearm = rearm || (p.Active != nil && *p.Active && !cur.Active)
	if rearm {
		th := cur.Threshold
		if p.Threshold != nil {
			th = *p.Threshold
		}
		if s.met(ctx, cur.Symbol, cur.Kind, th) {
			return domain.Alert{}, domain.ErrAlreadyMet
		}
	}
	a, err := s.Repo.Update(ctx, userID, id, p)
	if err != nil {
		return domain.Alert{}, err
	}
	s.publish(ctx)
	return a, nil
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	if err := s.Repo.Delete(ctx, userID, id); err != nil {
		return err
	}
	s.publish(ctx)
	return nil
}
