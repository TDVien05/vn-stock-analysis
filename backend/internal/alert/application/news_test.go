package application

import (
	"context"
	"reflect"
	"testing"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

func article(url string, at time.Time) domain.Article {
	return domain.Article{Title: "t " + url, URL: url, PublishedAt: &at}
}

func TestEvaluateNewsDedupeAndArmedAt(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.svc.Create(ctx, "u1", "FPT", domain.News, 0, true, "vi") // armed at t0
	noDate := domain.Article{Title: "undated", URL: "https://x/undated"}
	f.news.articles["FPT"] = []domain.Article{
		article("https://x/old", t0.Add(-time.Hour)),
		article("https://x/new", t0.Add(time.Hour)),
		noDate,
	}
	for i := 0; i < 3; i++ {
		if err := f.svc.EvaluateNews(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.repo.notes) != 1 || f.repo.notes[0].URL != "https://x/new" || f.repo.notes[0].EmailState != "pending" {
		t.Fatalf("%+v", f.repo.notes)
	}
	f.news.articles["FPT"] = append(f.news.articles["FPT"], article("https://x/second", t0.Add(2*time.Hour)))
	f.svc.EvaluateNews(ctx)
	if len(f.repo.notes) != 2 {
		t.Fatalf("notes %d", len(f.repo.notes))
	}
	if !f.repo.alerts["a01"].Active {
		t.Fatal("news alert must stay active")
	}
}

func TestEvaluateNewsRotates(t *testing.T) {
	ctx := context.Background()
	f := newFixture() // NewsMaxSymbols = 2
	for _, s := range []string{"FPT", "HPG", "MWG"} {
		f.svc.Create(ctx, "u1", s, domain.News, 0, false, "vi")
	}
	// u1 is capped at 3 alerts by the fixture, exactly enough.
	var passes [][]string
	for i := 0; i < 3; i++ {
		f.news.asked = nil
		f.svc.EvaluateNews(ctx)
		passes = append(passes, f.news.asked)
	}
	want := [][]string{{"FPT", "HPG"}, {"MWG", "FPT"}, {"HPG", "MWG"}}
	if !reflect.DeepEqual(passes, want) {
		t.Fatalf("%v, want %v", passes, want)
	}
}

func TestEvaluateNewsErrors(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.svc.Create(ctx, "u1", "FPT", domain.News, 0, false, "vi")
	f.svc.Create(ctx, "u1", "HPG", domain.News, 0, false, "vi")
	f.news.err["FPT"] = context.DeadlineExceeded // ordinary error: go on with HPG
	f.svc.EvaluateNews(ctx)
	if !reflect.DeepEqual(f.news.asked, []string{"FPT", "HPG"}) {
		t.Fatalf("asked %v", f.news.asked)
	}
	f.news.asked = nil
	f.svc.newsOffset = 0
	f.news.err["FPT"] = domain.ErrNewsUnavailable // quota or not configured: stop the pass
	f.svc.EvaluateNews(ctx)
	if !reflect.DeepEqual(f.news.asked, []string{"FPT"}) {
		t.Fatalf("asked %v", f.news.asked)
	}
}
