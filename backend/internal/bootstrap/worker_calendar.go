package bootstrap

import (
	"context"
	"log/slog"
	"time"

	market "stock-analysis/backend/internal/market/application"
	domain "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/platform/config"
)

// calendarTTL keeps the stored calendar readable through a weekend or a long holiday if the worker is down.
const calendarTTL = 72 * time.Hour

// syncCalendar fetches working dates and/or the trading session. A failure is logged and the previous
// data stays (the calendar then falls back to weekdays and the rough time window).
func syncCalendar(ctx context.Context, cal *market.Calendar, log *slog.Logger, days, session bool) {
	if days {
		start := time.Now()
		logSync(log, "calendar-days", "STO", start, run(ctx, cal.SyncDays))
	}
	if session {
		start := time.Now()
		logSync(log, "calendar-session", "STO", start, run(ctx, cal.SyncSession))
	}
}

// sessionInterval polls the session often while a trading day may be running, rarely otherwise.
func sessionInterval(cfg config.WorkerConfig, now time.Time) time.Duration {
	n := now.In(domain.VNZone)
	if m := n.Hour()*60 + n.Minute(); n.Weekday() != time.Saturday && n.Weekday() != time.Sunday && m >= 8*60 && m <= 15*60+30 {
		return cfg.SessionPoll
	}
	return 10 * time.Minute
}

// runCalendar keeps working dates (every WorkingDatesPoll) and the trading session fresh.
func runCalendar(ctx context.Context, cfg config.WorkerConfig, cal *market.Calendar, log *slog.Logger) {
	nextDays := time.Now().Add(cfg.WorkingDatesPoll)
	nextSession := time.Now().Add(sessionInterval(cfg, time.Now()))
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			days, session := !now.Before(nextDays), !now.Before(nextSession)
			if !days && !session {
				continue
			}
			syncCalendar(ctx, cal, log, days, session)
			if days {
				nextDays = time.Now().Add(cfg.WorkingDatesPoll)
			}
			if session {
				nextSession = time.Now().Add(sessionInterval(cfg, time.Now()))
			}
		}
	}
}
