// Package tinyfish calls TinyFish Search (TinySearch) and Fetch (TinyFetch) for the news feature.
//
// Docs used (read 2026-12-13): https://docs.tinyfish.ai/tinysearch/api/search,
// https://docs.tinyfish.ai/tinyfetch/api/fetch and the fetch OpenAPI spec at
// https://agent.tinyfish.ai/v1/openapi/fetch.
//   - Search: GET https://api.search.tinyfish.ai?query=...  Fetch: POST https://api.fetch.tinyfish.ai {"urls": [...]}.
//   - Auth: X-API-Key header. The key is never logged.
//   - Hobby plan: Search 30 requests/min and 12,000/day; Fetch 150 URLs/min and 1,000 URLs/day.
//   - 402 INSUFFICIENT_CREDITS and 429 with details.reason=free_allowance_exhausted are not retried
//     (daily allowance); a plain 429 and 503 are retried with backoff and jitter, honoring Retry-After.
//   - Fetch reports a failed URL in errors[], not as an HTTP error.
package tinyfish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/out"
)

const (
	maxBody      = 8 << 20 // a fetch of 10 pages in Markdown stays far below this
	maxFetchURLs = 10
)

// Budget is the shared outbound limit (one Redis counter for every API instance): AllowN counts n
// units in the window and reports whether the total is still within limit.
type Budget interface {
	AllowN(ctx context.Context, key string, n, limit int, window time.Duration) (bool, error)
}

// Config is the client setup, from env (TINYFISH_*).
type Config struct {
	APIKey          string
	SearchURL       string // https only
	FetchURL        string // https only
	Timeout         time.Duration
	MaxRetries      int
	SearchPerMinute int // requests, below the plan's limit
	FetchPerMinute  int // URLs, below the plan's limit
}

// Client implements out.Searcher and out.Fetcher.
type Client struct {
	cfg    Config
	http   *http.Client
	budget Budget
	log    *slog.Logger
	sleep  func(context.Context, time.Duration) error
}

var (
	_ out.Searcher = (*Client)(nil)
	_ out.Fetcher  = (*Client)(nil)
)

// New returns a client. It refuses a base URL that is not HTTPS.
func New(cfg Config, budget Budget, log *slog.Logger) (*Client, error) {
	for _, u := range []string{cfg.SearchURL, cfg.FetchURL} {
		p, err := url.Parse(u)
		if err != nil || p.Scheme != "https" || p.Host == "" {
			return nil, fmt.Errorf("tinyfish: base URL must be https: %q", u)
		}
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	return &Client{
		cfg:    cfg,
		http:   &http.Client{Timeout: cfg.Timeout},
		budget: budget,
		log:    log,
		sleep:  sleepCtx,
	}, nil
}

// Configured reports whether an API key is set.
func (c *Client) Configured() bool { return c.cfg.APIKey != "" }

type searchResponse struct {
	Results []struct {
		Title     string `json:"title"`
		Snippet   string `json:"snippet"`
		URL       string `json:"url"`
		SiteName  string `json:"site_name"`
		Publisher string `json:"publisher"`
		Date      string `json:"date"`
	} `json:"results"`
}

// Search runs one news search.
func (c *Client) Search(ctx context.Context, q out.SearchQuery) ([]domain.Article, error) {
	if !c.Configured() {
		return nil, domain.ErrNotConfigured
	}
	if err := c.take(ctx, "search", 1, c.cfg.SearchPerMinute); err != nil {
		return nil, err
	}
	v := url.Values{}
	v.Set("query", q.Query)
	v.Set("domain_type", "news")
	if q.Purpose != "" {
		v.Set("purpose", q.Purpose)
	}
	if q.Location != "" {
		v.Set("location", q.Location)
	}
	if q.Language != "" {
		v.Set("language", q.Language)
	}
	if len(q.Domains) > 0 {
		v.Set("include_domains", strings.Join(q.Domains, ","))
	}
	if q.RecencyMinutes > 0 {
		v.Set("recency_minutes", strconv.Itoa(q.RecencyMinutes))
	}
	u := strings.TrimRight(c.cfg.SearchURL, "/") + "?" + v.Encode()

	var res searchResponse
	if err := c.do(ctx, "search", 1, c.cfg.SearchPerMinute, http.MethodGet, u, nil, &res); err != nil {
		return nil, err
	}
	list := make([]domain.Article, 0, len(res.Results))
	for _, r := range res.Results {
		source := r.Publisher
		if source == "" {
			source = r.SiteName
		}
		at, text := domain.ParseDate(r.Date)
		list = append(list, domain.Article{
			URL: r.URL, Title: r.Title, Snippet: r.Snippet, Source: source, PublishedAt: at, DateText: text,
		})
	}
	return list, nil
}

type fetchResponse struct {
	Results []struct {
		URL  string          `json:"url"`
		Text json.RawMessage `json:"text"` // a string in Markdown format, null when extraction failed
	} `json:"results"`
	Errors []struct {
		URL   string `json:"url"`
		Error string `json:"error"`
	} `json:"errors"`
}

// Fetch reads up to 10 pages as Markdown. Pages that fail are left out.
func (c *Client) Fetch(ctx context.Context, urls []string) ([]out.Page, error) {
	if !c.Configured() {
		return nil, domain.ErrNotConfigured
	}
	if len(urls) == 0 {
		return nil, nil
	}
	if len(urls) > maxFetchURLs {
		urls = urls[:maxFetchURLs]
	}
	if err := c.take(ctx, "fetch", len(urls), c.cfg.FetchPerMinute); err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"urls":               urls,
		"format":             "markdown",
		"purpose":            "Read news articles about a listed company to write a short cited summary",
		"per_url_timeout_ms": 30000,
	})
	if err != nil {
		return nil, err
	}
	var res fetchResponse
	if err := c.do(ctx, "fetch", len(urls), c.cfg.FetchPerMinute, http.MethodPost, c.cfg.FetchURL, body, &res); err != nil {
		return nil, err
	}
	pages := make([]out.Page, 0, len(res.Results))
	for _, r := range res.Results {
		var text string
		if json.Unmarshal(r.Text, &text) != nil || strings.TrimSpace(text) == "" {
			continue
		}
		pages = append(pages, out.Page{URL: r.URL, Text: text})
	}
	if len(res.Errors) > 0 {
		codes := make([]string, len(res.Errors))
		for i, e := range res.Errors {
			codes[i] = e.Error
		}
		c.log.Info("tinyfish fetch partial", "failed", len(res.Errors), "codes", codes)
	}
	return pages, nil
}

// take spends n units of the shared per-minute budget. Over budget, it fails fast with ErrBusy
// rather than queueing users behind each other. A budget store that is down lets the call through:
// TinyFish's own 429 still protects the account.
func (c *Client) take(ctx context.Context, op string, n, limit int) error {
	if c.budget == nil || limit <= 0 {
		return nil
	}
	ok, err := c.budget.AllowN(ctx, "tinyfish:"+op, n, limit, time.Minute)
	if err != nil {
		c.log.Warn("tinyfish budget unavailable", "op", op, "err", err)
		return nil
	}
	if !ok {
		c.log.Warn("tinyfish budget used up", "op", op, "limit_per_minute", limit)
		return domain.ErrBusy
	}
	return nil
}

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Details struct {
			Reason       string `json:"reason"`
			NonRetryable bool   `json:"non_retryable"`
		} `json:"details"`
	} `json:"error"`
}

// do sends one request with retries on 429 (per-minute limit) and 5xx. Only the operation, status,
// error code, latency and attempt are logged.
func (c *Client) do(ctx context.Context, op string, n, limit int, method, u string, body []byte, dst any) error {
	var last error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		// The first attempt was paid by the caller; every retry is another call TinyFish counts.
		if attempt > 0 {
			if err := c.take(ctx, op, n, limit); err != nil {
				return err
			}
		}
		var rd io.Reader
		if body != nil {
			rd = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, rd)
		if err != nil {
			return fmt.Errorf("%w: build request", domain.ErrSourceFailed)
		}
		req.Header.Set("X-API-Key", c.cfg.APIKey)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		start := time.Now()
		resp, err := c.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			// The error text can hold the URL with the query, never the key (it is a header).
			last = fmt.Errorf("%w: %s transport error", domain.ErrSourceFailed, op)
			c.log.Warn("tinyfish request failed", "op", op, "attempt", attempt+1, "latency_ms", time.Since(start).Milliseconds())
			if err := c.backoff(ctx, attempt, ""); err != nil {
				return err
			}
			continue
		}
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, maxBody))
		resp.Body.Close()
		latency := time.Since(start).Milliseconds()

		if resp.StatusCode == http.StatusOK {
			if rerr != nil {
				return fmt.Errorf("%w: %s read body", domain.ErrSourceFailed, op)
			}
			if err := json.Unmarshal(raw, dst); err != nil {
				return fmt.Errorf("%w: %s decode body", domain.ErrSourceFailed, op)
			}
			c.log.Info("tinyfish call", "op", op, "status", resp.StatusCode, "latency_ms", latency, "attempt", attempt+1)
			return nil
		}

		var e apiError
		_ = json.Unmarshal(raw, &e)
		c.log.Warn("tinyfish call failed", "op", op, "status", resp.StatusCode, "code", e.Error.Code,
			"reason", e.Error.Details.Reason, "latency_ms", latency, "attempt", attempt+1)
		switch {
		case resp.StatusCode == http.StatusPaymentRequired,
			resp.StatusCode == http.StatusTooManyRequests && e.Error.Details.Reason == "free_allowance_exhausted",
			e.Error.Details.NonRetryable:
			return domain.ErrQuota
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			last = fmt.Errorf("%w: %s status %d", domain.ErrSourceFailed, op, resp.StatusCode)
			if resp.StatusCode == http.StatusTooManyRequests {
				last = domain.ErrBusy
			}
			if attempt < c.cfg.MaxRetries {
				if err := c.backoff(ctx, attempt, resp.Header.Get("Retry-After")); err != nil {
					return err
				}
			}
		default:
			// 400, 401, 403, 404: retrying gives the same answer.
			return fmt.Errorf("%w: %s status %d %s", domain.ErrSourceFailed, op, resp.StatusCode, e.Error.Code)
		}
	}
	return last
}

// backoff waits 1s, 2s, 4s... (capped at 10s) with up to 50% jitter, or Retry-After when given.
func (c *Client) backoff(ctx context.Context, attempt int, retryAfter string) error {
	if attempt >= c.cfg.MaxRetries {
		return nil
	}
	wait := time.Second << attempt
	if wait > 10*time.Second {
		wait = 10 * time.Second
	}
	wait += time.Duration(rand.Int64N(int64(wait / 2)))
	if s, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && s > 0 {
		wait = time.Duration(s) * time.Second
	} else if at, err := http.ParseTime(strings.TrimSpace(retryAfter)); err == nil {
		if d := time.Until(at); d > 0 {
			wait = d
		}
	}
	if wait > 30*time.Second {
		wait = 30 * time.Second
	}
	return c.sleep(ctx, wait)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
