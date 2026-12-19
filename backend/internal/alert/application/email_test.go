package application

import (
	"context"
	"strings"
	"testing"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

func pendingEmail(t *testing.T, f *fixture) {
	t.Helper()
	ctx := context.Background()
	a, _ := f.svc.Create(ctx, "u1", "FPT", domain.PriceAbove, 105, true, "vi")
	f.svc.fire(ctx, domain.Fire{Alert: a, Ref: "r", Value: 106})
	if f.repo.notes[0].EmailState != "pending" {
		t.Fatal("not pending")
	}
}

func TestDeliverEmailsSendsOnce(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	pendingEmail(t, f)
	for i := 0; i < 2; i++ {
		if err := f.svc.DeliverEmails(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.mailer.sent) != 1 || f.repo.notes[0].EmailState != "sent" {
		t.Fatalf("%+v %s", f.mailer.sent, f.repo.notes[0].EmailState)
	}
	m := f.mailer.sent[0]
	if m.to != "u1@example.com" || !strings.Contains(m.subject, "FPT") ||
		!strings.Contains(m.body, "https://app.example/alerts") || !strings.Contains(m.body, "Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư.") {
		t.Fatalf("%+v", m)
	}
}

func TestDeliverEmailsRetriesThenFails(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	pendingEmail(t, f)
	f.mailer.fail = 10
	want := []string{"pending", "pending", "failed"}
	for i, w := range want {
		f.svc.DeliverEmails(ctx)
		if got := f.repo.notes[0].EmailState; got != w {
			t.Fatalf("try %d: %s, want %s", i+1, got, w)
		}
	}
	f.svc.DeliverEmails(ctx)
	if f.repo.notes[0].EmailTries != 3 || len(f.mailer.sent) != 0 {
		t.Fatalf("tries %d", f.repo.notes[0].EmailTries)
	}
}

func TestDeliverEmailsRecoversAfterFailure(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	pendingEmail(t, f)
	f.mailer.fail = 1
	f.svc.DeliverEmails(ctx)
	f.svc.DeliverEmails(ctx)
	if f.repo.notes[0].EmailState != "sent" || len(f.mailer.sent) != 1 {
		t.Fatalf("%s", f.repo.notes[0].EmailState)
	}
}

func TestDeliverEmailsNeedsMailerAndSkipsStale(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	pendingEmail(t, f)
	f.mailer.off = true
	f.svc.DeliverEmails(ctx)
	if f.repo.notes[0].EmailState != "pending" {
		t.Fatal("touched without a mailer")
	}
	f.mailer.off = false
	f.repo.now = f.repo.now.Add(25 * time.Hour) // the email is now older than 24h
	f.svc.DeliverEmails(ctx)
	if len(f.mailer.sent) != 0 || f.repo.notes[0].EmailState != "pending" {
		t.Fatal("sent a stale email")
	}
}

func TestEmailTextEnglishAndNews(t *testing.T) {
	n := domain.Notification{Kind: domain.News, Symbol: "FPT", Title: "FPT lãi ròng tăng", URL: "https://x/a", Locale: "en"}
	subject, body := emailText(n, "https://app.example/")
	if !strings.HasPrefix(subject, "Alert: ") || !strings.Contains(body, "https://x/a") ||
		!strings.Contains(body, "For information only, not investment advice.") || !strings.Contains(body, "https://app.example/alerts") {
		t.Fatalf("%q\n%s", subject, body)
	}
	n = domain.Notification{Kind: domain.VolumeSpike, Symbol: "FPT", Value: 2.54, Threshold: 2, Locale: "vi"}
	if subject, _ := emailText(n, "https://app.example"); !strings.Contains(subject, "2.5") {
		t.Fatal(subject)
	}
}
