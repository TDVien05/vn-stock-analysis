package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

const corporateKey = "mkt:corporate"

// CorporateCache implements out.CorporateStore. Key: mkt:corporate (one JSON value, replaced whole).
type CorporateCache struct{ rdb *goredis.Client }

var _ out.CorporateStore = (*CorporateCache)(nil)

// NewCorporateCache returns the Redis-backed corporate events store.
func NewCorporateCache(rdb *goredis.Client) *CorporateCache { return &CorporateCache{rdb: rdb} }

// SaveCorporate stores the snapshot.
func (c *CorporateCache) SaveCorporate(ctx context.Context, s market.CorporateSnapshot, ttl time.Duration) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, corporateKey, b, ttl).Err()
}

// GetCorporate reads the snapshot or returns market.ErrNoData.
func (c *CorporateCache) GetCorporate(ctx context.Context) (market.CorporateSnapshot, error) {
	b, err := c.rdb.Get(ctx, corporateKey).Bytes()
	if errors.Is(err, goredis.Nil) {
		return market.CorporateSnapshot{}, market.ErrNoData
	}
	if err != nil {
		return market.CorporateSnapshot{}, err
	}
	var s market.CorporateSnapshot
	return s, json.Unmarshal(b, &s)
}
