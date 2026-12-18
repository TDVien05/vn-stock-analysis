package redis

import (
	"context"
	"encoding/json"
	"sync"

	goredis "github.com/redis/go-redis/v9"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// EventsChannel is the Redis Pub/Sub channel the worker publishes realtime market events on.
const EventsChannel = "mkt:events"

// MarketPublisher implements out.MarketPublisher (worker side).
type MarketPublisher struct{ rdb *goredis.Client }

var _ out.MarketPublisher = (*MarketPublisher)(nil)

// NewMarketPublisher returns a publisher.
func NewMarketPublisher(rdb *goredis.Client) *MarketPublisher { return &MarketPublisher{rdb: rdb} }

// Publish broadcasts one event.
func (p *MarketPublisher) Publish(ctx context.Context, e market.Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return p.rdb.Publish(ctx, EventsChannel, b).Err()
}

// MarketEvents implements out.MarketEvents (API side). One Redis subscription per process is
// fanned out to every connected client, so browsers never each hold a Redis connection.
type MarketEvents struct {
	mu   sync.Mutex
	subs map[chan market.Event]struct{}
}

var _ out.MarketEvents = (*MarketEvents)(nil)

// NewMarketEvents starts the shared subscription; it stops when ctx ends.
func NewMarketEvents(ctx context.Context, rdb *goredis.Client) *MarketEvents {
	m := &MarketEvents{subs: map[chan market.Event]struct{}{}}
	ps := rdb.Subscribe(ctx, EventsChannel) // go-redis reconnects and resubscribes by itself
	go func() {
		defer ps.Close()
		for msg := range ps.Channel() {
			var e market.Event
			if json.Unmarshal([]byte(msg.Payload), &e) == nil {
				m.broadcast(e)
			}
		}
		m.closeAll()
	}()
	go func() { <-ctx.Done(); _ = ps.Close() }()
	return m
}

func (m *MarketEvents) broadcast(e market.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for ch := range m.subs {
		select {
		case ch <- e:
		default: // slow client: drop rather than stall everyone
		}
	}
}

func (m *MarketEvents) closeAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for ch := range m.subs {
		delete(m.subs, ch)
		close(ch)
	}
}

// Subscribe registers a client; the returned channel closes when ctx ends.
func (m *MarketEvents) Subscribe(ctx context.Context) (<-chan market.Event, error) {
	ch := make(chan market.Event, 64)
	m.mu.Lock()
	m.subs[ch] = struct{}{}
	m.mu.Unlock()
	go func() {
		<-ctx.Done()
		m.mu.Lock()
		if _, ok := m.subs[ch]; ok {
			delete(m.subs, ch)
			close(ch)
		}
		m.mu.Unlock()
	}()
	return ch, nil
}
