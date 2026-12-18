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

const calendarKey = "mkt:calendar"

// CalendarCache implements out.CalendarStore. Key: mkt:calendar (JSON of the snapshot).
type CalendarCache struct{ rdb *goredis.Client }

var _ out.CalendarStore = (*CalendarCache)(nil)

// NewCalendarCache returns the Redis-backed calendar store.
func NewCalendarCache(rdb *goredis.Client) *CalendarCache { return &CalendarCache{rdb: rdb} }

// SaveCalendar stores the snapshot.
func (c *CalendarCache) SaveCalendar(ctx context.Context, s market.CalendarSnapshot, ttl time.Duration) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, calendarKey, b, ttl).Err()
}

// GetCalendar reads the snapshot or returns market.ErrNoData.
func (c *CalendarCache) GetCalendar(ctx context.Context) (market.CalendarSnapshot, error) {
	b, err := c.rdb.Get(ctx, calendarKey).Bytes()
	if errors.Is(err, goredis.Nil) {
		return market.CalendarSnapshot{}, market.ErrNoData
	}
	if err != nil {
		return market.CalendarSnapshot{}, err
	}
	var s market.CalendarSnapshot
	return s, json.Unmarshal(b, &s)
}
