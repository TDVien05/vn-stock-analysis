package application

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// Feed implements in.MarketFeed on top of the broadcast channel.
type Feed struct{ events out.MarketEvents }

var _ in.MarketFeed = (*Feed)(nil)

// NewFeed returns the read-side realtime service.
func NewFeed(events out.MarketEvents) *Feed { return &Feed{events: events} }

// Subscribe passes through to the broadcast hub.
func (f *Feed) Subscribe(ctx context.Context) (<-chan market.Event, error) {
	return f.events.Subscribe(ctx)
}
