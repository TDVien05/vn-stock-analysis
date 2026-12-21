package dnse

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// APIError is a non-2xx answer. Body is DNSE's error JSON (no credentials in it).
type APIError struct {
	Status int
	Code   string
	Body   string
}

func (e *APIError) Error() string { return fmt.Sprintf("dnse: http %d code %q", e.Status, e.Code) }

// Client calls DNSE REST. Every call goes through one rate limiter and retries transient errors.
type Client struct {
	cfg     Config
	http    *http.Client
	lim     *limiter
	log     *slog.Logger
	now     func() time.Time
	backoff func(attempt int) time.Duration
}

func NewClient(cfg Config, log *slog.Logger) (*Client, error) {
	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	if err := cfg.RequireCredentials(); err != nil {
		return nil, err
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	pool, err := loadRootCAs(cfg.CAFile)
	if err != nil {
		return nil, err
	}
	tr.TLSClientConfig.RootCAs = pool
	if cfg.ProxyURL != "" {
		pu, _ := url.Parse(cfg.ProxyURL)
		tr.Proxy = http.ProxyURL(pu)
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Transport: tr, Timeout: cfg.Timeout},
		lim:  newLimiter(cfg.RatePerSecond),
		log:  log,
		now:  time.Now,
		backoff: func(attempt int) time.Duration {
			base := time.Duration(1<<attempt) * 500 * time.Millisecond
			return base/2 + rand.N(base/2+1) // exponential with jitter
		},
	}, nil
}

// Get performs a signed GET and returns the raw JSON body.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	for attempt := 0; ; attempt++ {
		body, status, hdr, err := c.once(ctx, path, query)
		if err == nil && status/100 == 2 {
			return body, nil
		}
		var wait time.Duration
		retryable := false
		switch {
		case err != nil: // network / timeout
			retryable = ctx.Err() == nil
		case status == http.StatusTooManyRequests:
			retryable = true
			wait = untilReset(hdr, c.now())
		case status == 500 || status == 503:
			retryable = true
		}
		if b := c.backoff(attempt); b > wait {
			wait = b
		}
		if err == nil && status == http.StatusTooManyRequests {
			c.lim.hold(wait)
		}
		if !retryable || attempt >= c.cfg.MaxRetries {
			if err != nil {
				return nil, fmt.Errorf("dnse request failed: %w", scrub(err))
			}
			return nil, apiError(status, body)
		}
		c.log.Warn("dnse retry", "path", path, "status", status, "attempt", attempt+1, "wait", wait)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (c *Client) once(ctx context.Context, path string, q url.Values) ([]byte, int, http.Header, error) {
	if err := c.lim.wait(ctx); err != nil {
		return nil, 0, nil, err
	}
	nonce, err := newNonce()
	if err != nil {
		return nil, 0, nil, err
	}
	date := rfc1123(c.now())
	u := c.cfg.BaseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set(c.cfg.DateHeader, date)
	req.Header.Set("X-Api-Key", c.cfg.APIKey)
	req.Header.Set("X-Signature", signature(c.cfg.APIKey, c.cfg.APISecret, "GET", path, c.cfg.DateHeader, date, nonce))
	req.Header.Set("version", c.cfg.APIVersion)
	start := c.now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	c.log.Debug("dnse call", "path", path, "status", resp.StatusCode, "ms", c.now().Sub(start).Milliseconds(),
		"ratelimit_remaining", resp.Header.Get("X-RateLimit-Remaining"))
	return body, resp.StatusCode, resp.Header, err
}

func untilReset(h http.Header, now time.Time) time.Duration {
	if v := h.Get("Retry-After"); v != "" {
		if s, err := strconv.Atoi(v); err == nil {
			return time.Duration(s) * time.Second
		}
		if at, err := http.ParseTime(v); err == nil {
			if d := at.Sub(now); d > 0 {
				return d
			}
		}
	}
	if v := h.Get("X-RateLimit-Reset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			// Unix seconds, or seconds remaining; accept both.
			if n > 1_000_000_000 {
				if d := time.Unix(n, 0).Sub(now); d > 0 {
					return d
				}
				return 0
			}
			return time.Duration(n) * time.Second
		}
	}
	return 0
}

func apiError(status int, body []byte) error {
	e := &APIError{Status: status, Body: string(body)}
	var p struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(body, &p) == nil {
		e.Code = p.Code
	}
	return e
}

// scrub drops the URL from transport errors so nothing request-specific leaks into logs.
func scrub(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
