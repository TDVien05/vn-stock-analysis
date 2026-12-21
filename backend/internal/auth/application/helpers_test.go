package application

import (
	"context"
	"github.com/stretchr/testify/require"
	"stock-analysis/backend/internal/auth/adapter/out/security"
	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/out"
	"sync"
	"testing"
	"time"
)

type memUsers struct {
	mu   sync.Mutex
	byID map[string]user.User
}

func newMemUsers() *memUsers { return &memUsers{byID: map[string]user.User{}} }

func (m *memUsers) FindByEmail(_ context.Context, email string) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.byID {
		if u.Email == email {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

func (m *memUsers) FindByID(_ context.Context, id string) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (m *memUsers) Create(_ context.Context, u user.User) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.byID {
		if x.Email == u.Email {
			return user.User{}, user.ErrEmailTaken
		}
	}
	u.ID = "u-" + u.Email
	m.byID[u.ID] = u
	return u, nil
}

func (m *memUsers) UpdatePassword(_ context.Context, id, hash string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok {
		return user.ErrNotFound
	}
	u.PasswordHash, u.PasswordChangedAt = hash, at
	m.byID[id] = u
	return nil
}

func (m *memUsers) UpdateFullName(_ context.Context, id, name string) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	u.FullName = name
	m.byID[id] = u
	return u, nil
}

// clock is a test clock that moves only when told to.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// memSessions mimics the Redis store: the first Consume starts a grace window, later ones never extend it.
type memSessions struct {
	mu    sync.Mutex
	clk   *clock
	m     map[string]out.Session
	until map[string]time.Time // end of the grace window of used sessions
}

const testGrace = 30 * time.Second

func (s *memSessions) Create(_ context.Context, sess out.Session, h string, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[h] = sess
	return nil
}

func (s *memSessions) Consume(_ context.Context, h string) (out.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[h]
	if !ok {
		return out.Session{}, out.ErrSessionNotFound
	}
	now := s.clk.Now()
	if end, used := s.until[h]; used {
		if !now.Before(end) {
			delete(s.m, h)
			return out.Session{}, out.ErrSessionNotFound
		}
		return v, nil
	}
	s.until[h] = now.Add(testGrace)
	return v, nil
}

func (s *memSessions) Delete(_ context.Context, h string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, h)
	return nil
}

type fakeMailer struct {
	mu   sync.Mutex
	on   bool
	sent []sentMail
}

type sentMail struct{ To, Subject, Body string }

func (f *fakeMailer) Configured() bool { return f.on }

func (f *fakeMailer) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sentMail{to, subject, body})
	return nil
}

type memResets struct {
	mu sync.Mutex
	m  map[string]string
}

func (r *memResets) Save(_ context.Context, h, id string, _ time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[h] = id
	return nil
}

func (r *memResets) Take(_ context.Context, h string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.m[h]
	if !ok {
		return "", out.ErrResetNotFound
	}
	delete(r.m, h)
	return id, nil
}

// countLimiter allows max calls per key (the window is ignored).
type countLimiter struct {
	mu  sync.Mutex
	max int
	n   map[string]int
}

func (l *countLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[key]++
	return l.n[key] <= l.max, nil
}

type testEnv struct {
	svc      *Service
	sessions *memSessions
	resets   *memResets
	mailer   *fakeMailer
	clk      *clock
}

func newTestEnv(t *testing.T) testEnv {
	t.Helper()
	clk := &clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	sessions := &memSessions{clk: clk, m: map[string]out.Session{}, until: map[string]time.Time{}}
	env := testEnv{sessions: sessions, resets: &memResets{m: map[string]string{}}, mailer: &fakeMailer{on: true}, clk: clk}
	env.svc = NewService(newMemUsers(), sessions, security.NewBcryptHasher(4),
		security.NewJWTIssuer("test-secret-test-secret-test-secret!", "test", time.Minute), time.Hour).
		WithReset(ResetDeps{Mailer: env.mailer, Tokens: env.resets, Limiter: &countLimiter{max: 3, n: map[string]int{}},
			AppURL: "https://app.test/"})
	env.svc.now = clk.Now
	env.svc.spawn = func(f func()) { f() }
	created, err := env.svc.EnsureAdmin(context.Background(), "Admin@Example.com", "correct-horse", "Admin")
	require.NoError(t, err)
	require.True(t, created)
	return env
}

func newTestService(t *testing.T) (*Service, *memSessions) {
	t.Helper()
	env := newTestEnv(t)
	return env.svc, env.sessions
}

func (m *memUsers) FindByGoogleSub(_ context.Context, sub string) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.byID {
		if u.GoogleSub == sub {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

// LinkGoogle mirrors the guarded SQL UPDATE.
func (m *memUsers) LinkGoogle(_ context.Context, id, sub string, at time.Time) (user.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok || u.GoogleSub != "" {
		return user.User{}, user.ErrNotFound
	}
	u.GoogleSub = sub
	if u.EmailVerifiedAt.IsZero() {
		u.PasswordHash, u.PasswordChangedAt, u.EmailVerifiedAt = "", at, at
	}
	m.byID[id] = u
	return u, nil
}

func (m *memUsers) MarkEmailVerified(_ context.Context, id string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.byID[id]
	if !ok {
		return user.ErrNotFound
	}
	if u.EmailVerifiedAt.IsZero() {
		u.EmailVerifiedAt = at
		m.byID[id] = u
	}
	return nil
}

type memGoogleStates struct {
	mu sync.Mutex
	m  map[string]out.GoogleFlow
}

func (s *memGoogleStates) Save(_ context.Context, h string, f out.GoogleFlow, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[h] = f
	return nil
}

func (s *memGoogleStates) Take(_ context.Context, h string) (out.GoogleFlow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.m[h]
	if !ok {
		return out.GoogleFlow{}, out.ErrGoogleStateNotFound
	}
	delete(s.m, h)
	return f, nil
}

// fakeGoogle returns the claims it is given; the nonce is copied from the flow unless overridden.
type fakeGoogle struct {
	claims out.GoogleClaims
	err    error
	gotVer string
}

func (f *fakeGoogle) AuthURL(state, nonce, challenge string) string {
	return "https://google.test/auth?state=" + state + "&nonce=" + nonce + "&cc=" + challenge
}

func (f *fakeGoogle) Exchange(_ context.Context, _, verifier string) (out.GoogleClaims, error) {
	f.gotVer = verifier
	return f.claims, f.err
}
