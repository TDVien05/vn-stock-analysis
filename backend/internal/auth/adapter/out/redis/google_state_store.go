package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/auth/port/out"
)

// GoogleStateStore implements out.GoogleStateStore. Key: oauth:google:{sha256(state)} -> JSON flow.
type GoogleStateStore struct{ rdb *goredis.Client }

var _ out.GoogleStateStore = (*GoogleStateStore)(nil)

// NewGoogleStateStore returns a Redis store for Google sign-in flows.
func NewGoogleStateStore(rdb *goredis.Client) *GoogleStateStore { return &GoogleStateStore{rdb: rdb} }

func googleKey(stateHash string) string { return "oauth:google:" + stateHash }

// Save keeps the flow for ttl.
func (s *GoogleStateStore) Save(ctx context.Context, stateHash string, f out.GoogleFlow, ttl time.Duration) error {
	b, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("encode google flow: %w", err)
	}
	return s.rdb.Set(ctx, googleKey(stateHash), b, ttl).Err()
}

// Take reads and deletes the flow atomically (GETDEL), so a state works once.
func (s *GoogleStateStore) Take(ctx context.Context, stateHash string) (out.GoogleFlow, error) {
	raw, err := s.rdb.GetDel(ctx, googleKey(stateHash)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return out.GoogleFlow{}, out.ErrGoogleStateNotFound
	}
	if err != nil {
		return out.GoogleFlow{}, fmt.Errorf("redis getdel: %w", err)
	}
	var f out.GoogleFlow
	if err := json.Unmarshal(raw, &f); err != nil {
		return out.GoogleFlow{}, fmt.Errorf("decode google flow: %w", err)
	}
	return f, nil
}
