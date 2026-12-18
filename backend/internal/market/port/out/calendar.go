package out

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// CalendarSource is the upstream trading calendar (DNSE today). Only the worker calls it.
type CalendarSource interface {
	// WorkingDates returns the upcoming exchange working dates as "YYYY-MM-DD".
	WorkingDates(ctx context.Context) ([]string, error)
	// TradingSession returns the latest session event of a board, or market.ErrNoData.
	TradingSession(ctx context.Context, boardID, prodGroupID string) (market.TradingSession, error)
}

// CalendarStore keeps the calendar for the API to read (cache only, no upstream calls).
type CalendarStore interface {
	SaveCalendar(ctx context.Context, s market.CalendarSnapshot, ttl time.Duration) error
	// GetCalendar returns market.ErrNoData before the worker has stored one.
	GetCalendar(ctx context.Context) (market.CalendarSnapshot, error)
}
