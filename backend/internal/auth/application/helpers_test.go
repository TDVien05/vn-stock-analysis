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
	u.ID = "u-" + u.Email
	m.byID[u.ID] = u
	return u, nil
}

type memSessions struct {
	mu sync.Mutex
	m  map[string]out.Session
}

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
	delete(s.m, h)
	return v, nil
}

func (s *memSessions) Delete(_ context.Context, h string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, h)
	return nil
}

func newTestService(t *testing.T) (*Service, *memSessions) {
	t.Helper()
	sessions := &memSessions{m: map[string]out.Session{}}
	svc := NewService(newMemUsers(), sessions, security.NewBcryptHasher(4),
		security.NewJWTIssuer("test-secret-test-secret-test-secret!", "test", time.Minute), time.Hour)
	created, err := svc.EnsureAdmin(context.Background(), "Admin@Example.com", "correct-horse", "Admin")
	require.NoError(t, err)
	require.True(t, created)
	return svc, sessions
}
