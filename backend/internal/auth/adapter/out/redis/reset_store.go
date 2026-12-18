package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/auth/port/out"
)

// ResetStore implements out.ResetStore. Key: pwreset:{sha256(token)} -> owner (opaque, see application).
type ResetStore struct{ rdb *goredis.Client }

var _ out.ResetStore = (*ResetStore)(nil)

// NewResetStore returns a Redis reset token store.
func NewResetStore(rdb *goredis.Client) *ResetStore { return &ResetStore{rdb: rdb} }

func resetKey(tokenHash string) string { return "pwreset:" + tokenHash }

// Save keeps the token hash for ttl.
func (s *ResetStore) Save(ctx context.Context, tokenHash, owner string, ttl time.Duration) error {
	return s.rdb.Set(ctx, resetKey(tokenHash), owner, ttl).Err()
}

// Take reads and deletes the token atomically, so it works only once.
func (s *ResetStore) Take(ctx context.Context, tokenHash string) (string, error) {
	id, err := s.rdb.GetDel(ctx, resetKey(tokenHash)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", out.ErrResetNotFound
	}
	if err != nil {
		return "", fmt.Errorf("redis getdel: %w", err)
	}
	return id, nil
}
