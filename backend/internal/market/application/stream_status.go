package application

import (
	"context"
	"sort"

	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// Streaming implements in.StreamingQuery by reading what the worker recorded.
type Streaming struct{ store out.StreamingStore }

var _ in.StreamingQuery = (*Streaming)(nil)

// NewStreaming returns the read-side service.
func NewStreaming(store out.StreamingStore) *Streaming { return &Streaming{store: store} }

// Streaming returns the sorted realtime symbols.
func (s *Streaming) Streaming(ctx context.Context) ([]string, error) {
	syms, err := s.store.GetStreaming(ctx)
	if err != nil {
		return nil, err
	}
	sort.Strings(syms)
	return syms, nil
}
