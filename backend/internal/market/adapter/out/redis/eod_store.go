package redis

import (
	"context"
	"encoding/json"
	"time"

	goredis "github.com/redis/go-redis/v9"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

const (
	eodKey = "mkt:eod"
	eodTTL = 14 * 24 * time.Hour // renewed on every write
)

// EODStore implements out.EODStore. Key mkt:eod: hash, symbol -> JSON of market.EOD.
type EODStore struct{ rdb *goredis.Client }

var _ out.EODStore = (*EODStore)(nil)

// NewEODStore returns the Redis-backed end-of-day store.
func NewEODStore(rdb *goredis.Client) *EODStore { return &EODStore{rdb: rdb} }

func (s *EODStore) SaveEOD(ctx context.Context, e market.EOD) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	pipe := s.rdb.TxPipeline()
	pipe.HSet(ctx, eodKey, e.Symbol, b)
	pipe.Expire(ctx, eodKey, eodTTL)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *EODStore) GetEODs(ctx context.Context) (map[string]market.EOD, error) {
	raw, err := s.rdb.HGetAll(ctx, eodKey).Result()
	if err != nil {
		return nil, err
	}
	out := make(map[string]market.EOD, len(raw))
	for sym, v := range raw {
		var e market.EOD
		if json.Unmarshal([]byte(v), &e) == nil { // a broken entry only means "not swept"
			out[sym] = e
		}
	}
	return out, nil
}
