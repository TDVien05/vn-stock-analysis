package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"stock-analysis/backend/internal/news/port/out"
)

// Retention is how long stored news is kept, from env (NEWS_*_RETENTION). Zero keeps it forever.
type Retention struct {
	Content   time.Duration // page text, since it was read
	Articles  time.Duration // articles, since a search last returned them
	Summaries time.Duration // AI summaries and their cost, since they were generated
}

// Removed counts what one cleanup changed.
type Removed struct{ Contents, Articles, Summaries int64 }

// Cleaner applies the retention rules.
type Cleaner struct {
	Store out.Retention
	Keep  Retention
	Now   func() time.Time // defaults to time.Now
}

// Clean runs every enabled rule. A failing rule does not stop the others.
func (c Cleaner) Clean(ctx context.Context) (Removed, error) {
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	at := now()
	var (
		r    Removed
		errs []error
	)
	for _, rule := range []struct {
		name string
		keep time.Duration
		run  func(context.Context, time.Time) (int64, error)
		n    *int64
	}{
		{"content", c.Keep.Content, c.Store.ClearContent, &r.Contents},
		{"articles", c.Keep.Articles, c.Store.DeleteArticles, &r.Articles},
		{"summaries", c.Keep.Summaries, c.Store.DeleteSummaries, &r.Summaries},
	} {
		if rule.keep <= 0 {
			continue
		}
		n, err := rule.run(ctx, at.Add(-rule.keep))
		if err != nil {
			errs = append(errs, fmt.Errorf("clean news %s: %w", rule.name, err))
			continue
		}
		*rule.n = n
	}
	return r, errors.Join(errs...)
}
