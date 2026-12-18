package application

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/out"
)

var testNow = time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

type fakeSearch struct {
	configured bool
	hits       []domain.Article
	err        error
	calls      int
	last       out.SearchQuery
}

func (f *fakeSearch) Configured() bool { return f.configured }
func (f *fakeSearch) Search(_ context.Context, q out.SearchQuery) ([]domain.Article, error) {
	f.calls++
	f.last = q
	return f.hits, f.err
}

type fakeFetch struct {
	pages []out.Page
	err   error
	asked [][]string
}

func (f *fakeFetch) Fetch(_ context.Context, urls []string) ([]out.Page, error) {
	f.asked = append(f.asked, urls)
	return f.pages, f.err
}

type fakeChat struct {
	configured bool
	replies    []string
	prompts    []string
	systems    []string
}

func (f *fakeChat) Configured() bool { return f.configured }
func (f *fakeChat) Complete(_ context.Context, system, user string) (out.Reply, error) {
	f.systems = append(f.systems, system)
	f.prompts = append(f.prompts, user)
	text := f.replies[0]
	if len(f.replies) > 1 {
		f.replies = f.replies[1:]
	}
	return out.Reply{Text: text, Model: "test/model", PromptTokens: 10, CompletionTokens: 5}, nil
}

type fakeSymbols struct {
	names map[string]string
	err   error
}

func (f fakeSymbols) Name(_ context.Context, symbol string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	n, ok := f.names[symbol]
	if !ok {
		return "", domain.ErrUnknownSymbol
	}
	return n, nil
}

type fakeStore struct {
	mu        sync.Mutex
	articles  map[string][]domain.Article
	contents  map[string]string
	summaries []out.SummaryRecord
}

func newFakeStore() *fakeStore {
	return &fakeStore{articles: map[string][]domain.Article{}, contents: map[string]string{}}
}

func (f *fakeStore) SaveArticles(_ context.Context, symbol string, list []domain.Article) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.articles[symbol] = list
	return nil
}

func (f *fakeStore) Contents(_ context.Context, _ string, urls []string, _ time.Time) (map[string]string, error) {
	m := map[string]string{}
	for _, u := range urls {
		if c, ok := f.contents[u]; ok {
			m[u] = c
		}
	}
	return m, nil
}

func (f *fakeStore) SaveContent(_ context.Context, _, url, text string) error {
	f.contents[url] = text
	return nil
}

func (f *fakeStore) SaveSummary(_ context.Context, r out.SummaryRecord) error {
	f.summaries = append(f.summaries, r)
	return nil
}

type memCache struct {
	m    map[string][]byte
	sets int
}

func newMemCache() *memCache { return &memCache{m: map[string][]byte{}} }

func (c *memCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	b, ok := c.m[key]
	return b, ok, nil
}

func (c *memCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	c.m[key] = value
	c.sets++
	return nil
}

// adviceGuard is a stand-in for the insight guard: it trips on "nên mua".
func adviceGuard(text string) int {
	if strings.Contains(strings.ToLower(text), "nên mua") {
		return 0
	}
	return -1
}

type env struct {
	svc    *Service
	search *fakeSearch
	fetch  *fakeFetch
	chat   *fakeChat
	store  *fakeStore
	cache  *memCache
}

func at(day int) *time.Time {
	t := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	return &t
}

func newEnv() *env {
	e := &env{
		search: &fakeSearch{configured: true, hits: []domain.Article{
			{URL: "https://cafef.vn/a1", Title: "Bài 1", Snippet: "Tóm tắt 1", Source: "CafeF", PublishedAt: at(10)},
			{URL: "https://vietstock.vn/a2", Title: "Bài 2", Snippet: "Tóm tắt 2", Source: "Vietstock", PublishedAt: at(12)},
			{URL: "https://cafef.vn/fpt.html", Title: "Trang tổng hợp", Snippet: "Tin mới", DateText: "2 giờ trước"},
		}},
		fetch: &fakeFetch{},
		chat:  &fakeChat{configured: true, replies: []string{"Tin chính\n- FPT chia cổ tức [1]"}},
		store: newFakeStore(),
		cache: newMemCache(),
	}
	e.svc = NewService(Deps{
		Search: e.search, Fetch: e.fetch, Chat: e.chat, Guard: adviceGuard,
		Symbols: fakeSymbols{names: map[string]string{"FPT": "FPT"}},
		Store:   e.store, Cache: e.cache,
		Cfg: Settings{Domains: []string{"cafef.vn"}, Lookback: 720 * time.Hour, MaxResults: 10, FetchCount: 2},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now: func() time.Time { return testNow },
	})
	return e
}
