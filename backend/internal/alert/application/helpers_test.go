package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"time"

	"stock-analysis/backend/internal/alert/domain"
)

var t0 = time.Date(2026, 12, 17, 10, 0, 0, 0, domain.Zone)

// fakeRepo keeps alerts and notifications in memory and follows the SQL rules (ownership, atomic fire).
type fakeRepo struct {
	alerts map[string]*domain.Alert
	notes  []*domain.Notification
	seen   map[string]bool // (alert, ref) pairs notified, like the unique index
	seq    int
	now    time.Time
}

func newRepo() *fakeRepo {
	return &fakeRepo{alerts: map[string]*domain.Alert{}, seen: map[string]bool{}, now: t0}
}

func (r *fakeRepo) owned(userID, id string) (*domain.Alert, error) {
	a, ok := r.alerts[id]
	if !ok || a.UserID != userID {
		return nil, domain.ErrNotFound
	}
	return a, nil
}

func (r *fakeRepo) List(_ context.Context, userID string) ([]domain.Alert, error) {
	var out []domain.Alert
	for _, a := range r.alerts {
		if a.UserID == userID {
			out = append(out, *a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *fakeRepo) Get(_ context.Context, userID, id string) (domain.Alert, error) {
	a, err := r.owned(userID, id)
	if err != nil {
		return domain.Alert{}, err
	}
	return *a, nil
}

func (r *fakeRepo) Count(ctx context.Context, userID string) (int, error) {
	l, _ := r.List(ctx, userID)
	return len(l), nil
}

func (r *fakeRepo) Create(_ context.Context, a domain.Alert) (domain.Alert, error) {
	for _, o := range r.alerts {
		if o.UserID == a.UserID && o.Symbol == a.Symbol && o.Kind == a.Kind && o.Threshold == a.Threshold {
			return domain.Alert{}, domain.ErrDuplicate
		}
	}
	r.seq++
	a.ID, a.Active, a.ArmedAt, a.CreatedAt = fmt.Sprintf("a%02d", r.seq), true, r.now, r.now
	r.alerts[a.ID] = &a
	return a, nil
}

func (r *fakeRepo) Update(_ context.Context, userID, id string, p domain.Patch) (domain.Alert, error) {
	a, err := r.owned(userID, id)
	if err != nil {
		return domain.Alert{}, err
	}
	changed := p.Threshold != nil && *p.Threshold != a.Threshold
	if p.Threshold != nil {
		a.Threshold = *p.Threshold
	}
	if p.Email != nil {
		a.Email = *p.Email
	}
	switch {
	case changed:
		a.Active, a.ArmedAt = true, r.now
	case p.Active != nil:
		if *p.Active && !a.Active {
			a.ArmedAt = r.now
		}
		a.Active = *p.Active
	}
	return *a, nil
}

func (r *fakeRepo) Delete(_ context.Context, userID, id string) error {
	if _, err := r.owned(userID, id); err != nil {
		return err
	}
	delete(r.alerts, id)
	return nil
}

func (r *fakeRepo) active(news bool) []domain.Alert {
	var out []domain.Alert
	for _, a := range r.alerts {
		if a.Active && (a.Kind == domain.News) == news {
			out = append(out, *a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *fakeRepo) ActiveMarketAlerts(context.Context) ([]domain.Alert, error) {
	return r.active(false), nil
}
func (r *fakeRepo) ActiveNewsAlerts(context.Context) ([]domain.Alert, error) {
	return r.active(true), nil
}

func (r *fakeRepo) AlertedCounts(context.Context) ([]domain.SymbolCount, error) {
	users := map[string]map[string]bool{}
	for _, a := range r.active(false) {
		if users[a.Symbol] == nil {
			users[a.Symbol] = map[string]bool{}
		}
		users[a.Symbol][a.UserID] = true
	}
	var out []domain.SymbolCount
	for s, u := range users {
		out = append(out, domain.SymbolCount{Symbol: s, Users: len(u)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out, nil
}

func (r *fakeRepo) Fire(_ context.Context, f domain.Fire) (bool, error) {
	a, ok := r.alerts[f.Alert.ID]
	if !ok || !a.Active || a.Threshold != f.Alert.Threshold || !a.ArmedAt.Equal(f.Alert.ArmedAt) {
		return false, nil
	}
	if r.seen[a.ID+"|"+f.Ref] {
		return false, nil
	}
	r.seen[a.ID+"|"+f.Ref] = true
	a.Active = !a.Kind.IsPrice()
	state := "none"
	if a.Email {
		state = "pending"
	}
	r.seq++
	r.notes = append(r.notes, &domain.Notification{
		ID: fmt.Sprintf("n%02d", r.seq), UserID: a.UserID, Kind: a.Kind, Symbol: a.Symbol, Ref: f.Ref, Threshold: a.Threshold,
		Value: f.Value, Title: f.Title, URL: f.URL, Locale: a.Locale, EmailState: state, CreatedAt: r.now,
	})
	return true, nil
}

func (r *fakeRepo) ClaimEmails(_ context.Context, since time.Time, max int) ([]domain.Notification, error) {
	var out []domain.Notification
	for _, n := range r.notes {
		if n.EmailState == "pending" && n.CreatedAt.After(since) && len(out) < max {
			n.EmailState, n.EmailTries = "sending", n.EmailTries+1
			out = append(out, *n)
		}
	}
	return out, nil
}

func (r *fakeRepo) FinishEmail(_ context.Context, id, state string) error {
	for _, n := range r.notes {
		if n.ID == id && n.EmailState == "sending" {
			n.EmailState = state
		}
	}
	return nil
}

func (r *fakeRepo) Notifications(_ context.Context, userID string, limit int) ([]domain.Notification, error) {
	var out []domain.Notification
	for i := len(r.notes) - 1; i >= 0 && len(out) < limit; i-- {
		if r.notes[i].UserID == userID {
			out = append(out, *r.notes[i])
		}
	}
	return out, nil
}

func (r *fakeRepo) UnreadCount(_ context.Context, userID string) (int, error) {
	n := 0
	for _, x := range r.notes {
		if x.UserID == userID && x.ReadAt == nil {
			n++
		}
	}
	return n, nil
}

func (r *fakeRepo) MarkRead(_ context.Context, userID string, upTo time.Time) error {
	for _, n := range r.notes {
		if n.UserID == userID && !n.CreatedAt.After(upTo) {
			t := r.now
			n.ReadAt = &t
		}
	}
	return nil
}

type fakeDir struct {
	listed map[string]bool
	err    error
}

func (d fakeDir) Exists(_ context.Context, s string) (bool, error) { return d.listed[s], d.err }

type fakePub struct{ last []domain.SymbolCount }

func (p *fakePub) Publish(_ context.Context, c []domain.SymbolCount) error { p.last = c; return nil }

type fakeMarket struct {
	quotes  map[string]domain.Quote
	bars    map[string][]domain.DayVolume
	failBar map[string]bool
	barCall int
}

func (m *fakeMarket) Quote(_ context.Context, s string) (domain.Quote, bool) {
	q, ok := m.quotes[s]
	return q, ok
}

func (m *fakeMarket) DailyVolumes(_ context.Context, s string) ([]domain.DayVolume, error) {
	m.barCall++
	if m.failBar[s] {
		return nil, errors.New("boom")
	}
	return m.bars[s], nil
}

type fakeNews struct {
	articles map[string][]domain.Article
	err      map[string]error
	asked    []string
}

func (n *fakeNews) Important(_ context.Context, s string) ([]domain.Article, error) {
	n.asked = append(n.asked, s)
	return n.articles[s], n.err[s]
}

type fakeContacts struct{ emails map[string]string }

func (c fakeContacts) Email(_ context.Context, id string) (string, error) {
	if e, ok := c.emails[id]; ok {
		return e, nil
	}
	return "", errors.New("no user")
}

type sentMail struct{ to, subject, body string }

type fakeMailer struct {
	off  bool
	fail int // the next fail sends error
	sent []sentMail
}

func (m *fakeMailer) Configured() bool { return !m.off }

func (m *fakeMailer) Send(_ context.Context, to, subject, body string) error {
	if m.fail > 0 {
		m.fail--
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, sentMail{to, subject, body})
	return nil
}

type fixture struct {
	svc    *Service
	repo   *fakeRepo
	pub    *fakePub
	market *fakeMarket
	news   *fakeNews
	mailer *fakeMailer
}

func newFixture() *fixture {
	f := &fixture{
		repo:   newRepo(),
		pub:    &fakePub{},
		market: &fakeMarket{quotes: map[string]domain.Quote{}, bars: map[string][]domain.DayVolume{}, failBar: map[string]bool{}},
		news:   &fakeNews{articles: map[string][]domain.Article{}, err: map[string]error{}},
		mailer: &fakeMailer{},
	}
	f.svc = NewService(Deps{
		Repo: f.repo, Symbols: fakeDir{listed: map[string]bool{"FPT": true, "VNM": true, "HPG": true, "MWG": true}},
		Pub: f.pub, Market: f.market, News: f.news, Contacts: fakeContacts{map[string]string{"u1": "u1@example.com"}},
		Mailer: f.mailer, Cfg: Settings{Max: 3, NewsMaxSymbols: 2, AppURL: "https://app.example"},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return f.repo.now },
	})
	return f
}
