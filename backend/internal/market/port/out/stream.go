package out

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// MarketStream is the upstream realtime feed (DNSE WebSocket today). Only the worker uses it.
type MarketStream interface {
	// Run keeps one connection alive (reconnecting with backoff) and calls handle for every update
	// until ctx is cancelled or a non-recoverable error occurs.
	Run(ctx context.Context, spec market.StreamSpec, handle func(market.Event)) error
}

// MarketPublisher broadcasts updates from the worker to API instances.
type MarketPublisher interface {
	Publish(ctx context.Context, e market.Event) error
}

// MarketEvents delivers broadcast updates inside an API instance.
type MarketEvents interface {
	// Subscribe returns a channel closed when ctx ends. Slow consumers lose events instead of blocking others.
	Subscribe(ctx context.Context) (<-chan market.Event, error)
}
