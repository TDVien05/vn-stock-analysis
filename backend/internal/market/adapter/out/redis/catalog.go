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
	catalogKey = "mkt:catalog"
	trackKey   = "mkt:track:req"
)

// Catalog implements out.CatalogCache and out.TrackQueue.
// Keys: mkt:catalog (JSON list of instruments), mkt:track:req (sorted set: symbol -> last seen unix seconds).
type Catalog struct{ rdb *goredis.Client }

var (
	_ out.CatalogCache = (*Catalog)(nil)
	_ out.TrackQueue   = (*Catalog)(nil)
)

// NewCatalog returns the Redis-backed catalog cache and track queue.
func NewCatalog(rdb *goredis.Client) *Catalog { return &Catalog{rdb: rdb} }

func (c *Catalog) SaveCatalog(ctx context.Context, items []market.Instrument, ttl time.Duration) error {
	b, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, catalogKey, b, ttl).Err()
}

func (c *Catalog) GetCatalog(ctx context.Context) ([]market.Instrument, error) {
	b, err := c.rdb.Get(ctx, catalogKey).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, market.ErrNoData
	}
	if err != nil {
		return nil, err
	}
	var items []market.Instrument
	if err := json.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *Catalog) Touch(ctx context.Context, symbol string) error {
	return c.rdb.ZAdd(ctx, trackKey, goredis.Z{Score: float64(time.Now().Unix()), Member: symbol}).Err()
}

func (c *Catalog) Requested(ctx context.Context) ([]market.TrackRequest, error) {
	zs, err := c.rdb.ZRangeWithScores(ctx, trackKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	out := make([]market.TrackRequest, 0, len(zs))
	for _, z := range zs {
		s, ok := z.Member.(string)
		if !ok {
			continue
		}
		out = append(out, market.TrackRequest{Symbol: s, LastSeen: time.Unix(int64(z.Score), 0)})
	}
	return out, nil
}

func (c *Catalog) Forget(ctx context.Context, symbols ...string) error {
	if len(symbols) == 0 {
		return nil
	}
	members := make([]any, len(symbols))
	for i, s := range symbols {
		members[i] = s
	}
	return c.rdb.ZRem(ctx, trackKey, members...).Err()
}
