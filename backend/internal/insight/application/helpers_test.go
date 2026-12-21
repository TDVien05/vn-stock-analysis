package application

import (
	"context"
	"io"
	"log/slog"
	"time"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/out"
)

type fakeCandles struct {
	list        []domain.Candle
	fetched     time.Time
	err         error
	index       []domain.Candle
	indexErr    error
	intraday    domain.History
	intradayErr error
}

func (f fakeCandles) Daily(context.Context, string) (domain.History, error) {
	return domain.History{Candles: f.list, FetchedAt: f.fetched}, f.err
}

func (f fakeCandles) Index(context.Context) (domain.History, error) {
	return domain.History{Candles: f.index}, f.indexErr
}

func (f fakeCandles) Intraday(context.Context, string) (domain.History, error) {
	return f.intraday, f.intradayErr
}

// fakeChat answers from a queue; the last answer repeats.
type fakeChat struct {
	configured bool
	answers    []string
	err        error
	calls      int
	system     string
	users      []string
	failFrom   int // the call with this number and every later one fails (0: never)
}

func (f *fakeChat) Configured() bool { return f.configured }
func (f *fakeChat) Complete(_ context.Context, system, user string) (out.Reply, error) {
	f.calls++
	f.system = system
	f.users = append(f.users, user)
	if f.err != nil {
		return out.Reply{}, f.err
	}
	if f.failFrom > 0 && f.calls >= f.failFrom {
		return out.Reply{}, domain.ErrLLMFailed
	}
	i := f.calls - 1
	if i >= len(f.answers) {
		i = len(f.answers) - 1
	}
	return out.Reply{Text: f.answers[i], Model: "test/chat", PromptTokens: 10, CompletionTokens: 5}, nil
}

type memCache struct{ kv map[string][]byte }

func (c *memCache) Get(_ context.Context, k string) ([]byte, bool, error) {
	b, ok := c.kv[k]
	return b, ok, nil
}
func (c *memCache) Set(_ context.Context, k string, v []byte, _ time.Duration) error {
	c.kv[k] = v
	return nil
}

func candles(n int) []domain.Candle {
	out := make([]domain.Candle, n)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range out {
		c := 50 + float64(i%10)
		out[i] = domain.Candle{Time: day.AddDate(0, 0, i), Open: c, High: c + 1, Low: c - 1, Close: c, Volume: 1000}
	}
	return out
}

type rig struct {
	svc   *Service
	chat  *fakeChat
	cache *memCache
}

func newRig(cd fakeCandles, answers ...string) *rig {
	if len(answers) == 0 {
		answers = []string{"Tổng quan\nGiá đóng cửa 59."}
	}
	chat := &fakeChat{configured: true, answers: answers}
	cache := &memCache{kv: map[string][]byte{}}
	svc := NewService(Deps{
		Candles: cd, Chat: chat, Cache: cache,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now: func() time.Time { return time.Unix(1000, 0) },
	})
	return &rig{svc: svc, chat: chat, cache: cache}
}

func req(style domain.Style, margin bool) domain.Request {
	return domain.Request{Symbol: "fpt", Style: style, Margin: margin, Locale: "vi"}
}

type fakeClock struct {
	clock domain.MarketClock
	err   error
}

func (f fakeClock) Clock(context.Context) (domain.MarketClock, error) { return f.clock, f.err }
