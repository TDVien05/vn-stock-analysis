package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRetention struct {
	content, articles, summaries time.Time // the cutoff each rule was called with
	err                          error     // returned by DeleteArticles
}

func (f *fakeRetention) ClearContent(_ context.Context, before time.Time) (int64, error) {
	f.content = before
	return 1, nil
}

func (f *fakeRetention) DeleteArticles(_ context.Context, before time.Time) (int64, error) {
	f.articles = before
	return 2, f.err
}

func (f *fakeRetention) DeleteSummaries(_ context.Context, before time.Time) (int64, error) {
	f.summaries = before
	return 3, nil
}

func TestCleanUsesEachRetention(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	f := &fakeRetention{}
	day := 24 * time.Hour
	c := Cleaner{Store: f, Keep: Retention{Content: 7 * day, Articles: 90 * day, Summaries: 365 * day},
		Now: func() time.Time { return now }}
	got, err := c.Clean(context.Background())
	if err != nil || got != (Removed{Contents: 1, Articles: 2, Summaries: 3}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if !f.content.Equal(now.Add(-7*day)) || !f.articles.Equal(now.Add(-90*day)) || !f.summaries.Equal(now.Add(-365*day)) {
		t.Fatalf("cutoffs: %v %v %v", f.content, f.articles, f.summaries)
	}
}

func TestCleanSkipsDisabledRulesAndGoesOnAfterAFailure(t *testing.T) {
	f := &fakeRetention{err: errors.New("db down")}
	c := Cleaner{Store: f, Keep: Retention{Articles: time.Hour, Summaries: time.Hour}}
	got, err := c.Clean(context.Background())
	if err == nil {
		t.Fatal("want the failure reported")
	}
	if !f.content.IsZero() {
		t.Fatal("a zero retention must not delete anything")
	}
	if got.Summaries != 3 || got.Articles != 0 {
		t.Fatalf("got %+v", got)
	}
}
