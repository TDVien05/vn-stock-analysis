package in

import "context"

// StreamingQuery says which symbols currently receive realtime data (the rest refresh over REST only).
type StreamingQuery interface {
	Streaming(ctx context.Context) ([]string, error)
}
