package application

import (
	"context"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

// Evaluate checks every active price and volume alert against the cached market data. Each symbol is read
// once; one symbol failing does not stop the others.
func (s *Service) Evaluate(ctx context.Context) error {
	alerts, err := s.Repo.ActiveMarketAlerts(ctx)
	if err != nil {
		return err
	}
	bySymbol := map[string][]domain.Alert{}
	for _, a := range alerts {
		bySymbol[a.Symbol] = append(bySymbol[a.Symbol], a)
	}
	for sym, list := range bySymbol {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.evaluateSymbol(ctx, sym, list)
	}
	return nil
}

func (s *Service) evaluateSymbol(ctx context.Context, symbol string, alerts []domain.Alert) {
	q, ok := s.Market.Quote(ctx, symbol)
	if !ok {
		return
	}
	var bars []domain.DayVolume
	for _, a := range alerts {
		if a.Kind == domain.VolumeSpike {
			var err error
			if bars, err = s.Market.DailyVolumes(ctx, symbol); err != nil {
				s.Log.Warn("alert daily volumes failed", "symbol", symbol, "err", err)
			}
			break
		}
	}
	for _, a := range alerts {
		f := domain.Fire{Alert: a}
		switch a.Kind {
		case domain.VolumeSpike:
			v, hit := a.HitVolume(q, bars)
			f.Value, f.Ref = v, domain.Day(q.Time)
			if !hit {
				continue
			}
		default:
			v, hit := a.HitPrice(q)
			f.Value, f.Ref = v, s.Now().UTC().Format(time.RFC3339Nano)
			if !hit {
				continue
			}
		}
		s.fire(ctx, f)
	}
}

func (s *Service) fire(ctx context.Context, f domain.Fire) {
	fired, err := s.Repo.Fire(ctx, f)
	if err != nil {
		s.Log.Error("alert fire failed", "alert_id", f.Alert.ID, "err", err)
		return
	}
	if fired {
		s.Log.Info("alert fired", "alert_id", f.Alert.ID, "kind", f.Alert.Kind, "symbol", f.Alert.Symbol)
	}
}
