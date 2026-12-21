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

const (
	companySummaryKey = "mkt:company:summary" // JSON map symbol -> {sector, shares}
	companyKeyPrefix  = "mkt:company:"        // + symbol (upper case, so never "summary")
)

// CompanyCache implements out.CompanyCache.
type CompanyCache struct{ rdb *goredis.Client }

var _ out.CompanyCache = (*CompanyCache)(nil)

// NewCompanyCache returns the Redis-backed company profile cache.
func NewCompanyCache(rdb *goredis.Client) *CompanyCache { return &CompanyCache{rdb: rdb} }

func (c *CompanyCache) get(ctx context.Context, key string, dst any) error {
	b, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return market.ErrNoData
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

func (c *CompanyCache) set(ctx context.Context, key string, v any, ttl time.Duration) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

// GetSummaries reads the summary map or returns market.ErrNoData.
func (c *CompanyCache) GetSummaries(ctx context.Context) (map[string]market.CompanySummary, error) {
	var m map[string]market.CompanySummary
	if err := c.get(ctx, companySummaryKey, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]market.CompanySummary{}
	}
	return m, nil
}

// SaveSummaries stores the summary map.
func (c *CompanyCache) SaveSummaries(ctx context.Context, s map[string]market.CompanySummary, ttl time.Duration) error {
	return c.set(ctx, companySummaryKey, s, ttl)
}

// GetCompany reads one profile or returns market.ErrNoData.
func (c *CompanyCache) GetCompany(ctx context.Context, symbol string) (market.Company, error) {
	var v market.Company
	err := c.get(ctx, companyKeyPrefix+symbol, &v)
	return v, err
}

// SaveCompany stores one profile.
func (c *CompanyCache) SaveCompany(ctx context.Context, v market.Company, ttl time.Duration) error {
	return c.set(ctx, companyKeyPrefix+v.Symbol, v, ttl)
}

// Invalidate deletes the summary and the profiles of the symbols.
func (c *CompanyCache) Invalidate(ctx context.Context, symbols []string) error {
	keys := make([]string, 0, len(symbols)+1)
	keys = append(keys, companySummaryKey)
	for _, s := range symbols {
		keys = append(keys, companyKeyPrefix+s)
	}
	return c.rdb.Del(ctx, keys...).Err()
}
