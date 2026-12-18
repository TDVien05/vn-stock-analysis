package out

import (
	"context"
	"time"
)

// StreamingStore records which symbols currently get realtime WebSocket data, so the API can tell users.
type StreamingStore interface {
	SaveStreaming(ctx context.Context, symbols []string, ttl time.Duration) error
	GetStreaming(ctx context.Context) ([]string, error)
}
