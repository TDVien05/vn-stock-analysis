package application

import (
	"context"
	"errors"
	"sort"

	"stock-analysis/backend/internal/alert/domain"
)

// EvaluateNews notifies about important articles. Each pass searches at most Cfg.NewsMaxSymbols symbols
// and rotates through the rest on the next passes, so the search quota is spent evenly.
func (s *Service) EvaluateNews(ctx context.Context) error {
	alerts, err := s.Repo.ActiveNewsAlerts(ctx)
	if err != nil {
		return err
	}
	bySymbol := map[string][]domain.Alert{}
	for _, a := range alerts {
		bySymbol[a.Symbol] = append(bySymbol[a.Symbol], a)
	}
	for _, sym := range s.nextSymbols(bySymbol) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		arts, err := s.News.Important(ctx, sym)
		if errors.Is(err, domain.ErrNewsUnavailable) {
			return nil // not configured or out of quota: the rest would fail the same way
		}
		if err != nil {
			s.Log.Warn("alert news search failed", "symbol", sym, "err", err)
			continue
		}
		for _, art := range arts {
			if art.PublishedAt == nil || art.URL == "" {
				continue
			}
			for _, a := range bySymbol[sym] {
				if art.PublishedAt.After(a.ArmedAt) {
					s.fire(ctx, domain.Fire{Alert: a, Ref: art.URL, Title: art.Title, URL: art.URL})
				}
			}
		}
	}
	return nil
}

// nextSymbols picks the symbols of this pass and moves the rotation on.
func (s *Service) nextSymbols(bySymbol map[string][]domain.Alert) []string {
	all := make([]string, 0, len(bySymbol))
	for sym := range bySymbol {
		all = append(all, sym)
	}
	sort.Strings(all)
	if len(all) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := min(len(all), s.Cfg.NewsMaxSymbols)
	start := s.newsOffset % len(all)
	picked := make([]string, n)
	for i := range picked {
		picked[i] = all[(start+i)%len(all)]
	}
	s.newsOffset = start + n
	return picked
}
