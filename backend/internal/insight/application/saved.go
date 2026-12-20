package application

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"net/http"
	"time"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
)

// DefaultMaxSaved is how many readings one user keeps; the oldest go first.
const DefaultMaxSaved = 50

// saveWindow bounds the save after a reading: it runs on its own clock because the request's may be nearly spent.
const saveWindow = 15 * time.Second

// keep saves the reading for its user and notes the saved copy on it. A failure is logged (never the text)
// and leaves SavedID empty: the reading itself is still given to the user.
func (s *Service) keep(ctx context.Context, userID string, a *in.Analysis) {
	if userID == "" || s.Store == nil || a.Technical == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveWindow)
	defer cancel()
	r, err := s.Store.Insert(ctx, domain.SavedReading{
		UserID: userID, Symbol: a.Symbol, Style: a.Style, Margin: a.Margin, Locale: a.Locale, Text: a.Text,
		Model: a.Model, PromptVersion: PromptVersion, Sections: a.Sections, Verdict: a.Verdict, Dropped: a.Dropped,
		Data: a.Data, Technical: a.Technical, GeneratedAt: a.GeneratedAt,
	})
	if err != nil {
		s.Log.Warn("save reading failed", "symbol", a.Symbol, "err", err)
		return
	}
	a.SavedID, a.HasChart = r.ID, r.ChartKey != ""
	keys, err := s.Store.Trim(ctx, userID, s.MaxSaved)
	if err != nil {
		s.Log.Warn("trim saved readings failed", "err", err)
	}
	s.removeCharts(ctx, keys)
}

// removeCharts deletes pictures whose rows are already gone. A failure leaves an orphan object, so it is logged.
func (s *Service) removeCharts(ctx context.Context, keys []string) {
	for _, k := range keys {
		if k == "" || s.Files == nil {
			continue
		}
		if err := s.Files.Delete(ctx, k); err != nil {
			s.Log.Warn("delete chart object failed", "key", k, "err", err)
		}
	}
}

func (s *Service) Saved(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error) {
	if symbol != "" {
		sym, err := domain.NormalizeSymbol(symbol)
		if err != nil {
			return nil, err
		}
		symbol = sym
	}
	return s.Store.List(ctx, userID, symbol)
}

func (s *Service) SavedOne(ctx context.Context, userID, id string) (domain.SavedReading, error) {
	return s.Store.Get(ctx, userID, id)
}

func (s *Service) DeleteSaved(ctx context.Context, userID, id string) error {
	key, err := s.Store.Delete(ctx, userID, id)
	if err != nil {
		return err
	}
	s.removeCharts(ctx, []string{key})
	return nil
}

// AttachChart stores the first picture of a reading. The object key is made here from ids only.
func (s *Service) AttachChart(ctx context.Context, userID, id string, data []byte) (domain.SavedReading, error) {
	r, err := s.Store.Get(ctx, userID, id)
	if err != nil || r.ChartKey != "" {
		return r, err // not the user's, or the first picture already won
	}
	if err := checkChart(data); err != nil {
		return domain.SavedReading{}, err
	}
	key := fmt.Sprintf("insight/%s/%s.png", userID, r.ID)
	if err := s.Files.Put(ctx, key, data, "image/png"); err != nil {
		return domain.SavedReading{}, err
	}
	out, err := s.Store.SetChart(ctx, userID, id, key, "image/png", s.Now().UTC())
	if err != nil {
		if delErr := s.Files.Delete(ctx, key); delErr != nil {
			s.Log.Warn("delete chart object failed", "key", key, "err", delErr)
		}
		return domain.SavedReading{}, err
	}
	return out, nil
}

// checkChart accepts a PNG by its content (not by what the client says) with a readable header and a sane size.
func checkChart(data []byte) error {
	if len(data) > domain.MaxChartBytes {
		return domain.ErrChartTooLarge
	}
	if http.DetectContentType(data) != "image/png" {
		return domain.ErrChartType
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return domain.ErrChartType
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > domain.MaxChartSide || cfg.Height > domain.MaxChartSide {
		return domain.ErrChartSize
	}
	return nil
}

func (s *Service) SavedChart(ctx context.Context, userID, id string) ([]byte, string, error) {
	r, err := s.Store.Get(ctx, userID, id)
	if err != nil {
		return nil, "", err
	}
	if r.ChartKey == "" {
		return nil, "", domain.ErrNotFound
	}
	data, err := s.Files.Get(ctx, r.ChartKey)
	if err != nil {
		return nil, "", err
	}
	return data, r.ChartType, nil
}
