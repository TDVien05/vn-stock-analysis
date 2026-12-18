// Package redis holds Redis-backed adapters: refresh-token sessions.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"stock-analysis/backend/internal/auth/port/out"
)

// SessionStore implements out.SessionStore. Key: sess:{sha256(refresh token)}.
type SessionStore struct{ rdb *goredis.Client }

// NewSessionStore returns a Redis session store.
func NewSessionStore(rdb *goredis.Client) *SessionStore { return &SessionStore{rdb: rdb} }

type sessionValue struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func sessionKey(tokenHash string) string { return "sess:" + tokenHash }

// Create saves a session with a TTL.
func (s *SessionStore) Create(ctx context.Context, sess out.Session, tokenHash string, ttl time.Duration) error {
	b, err := json.Marshal(sessionValue{ID: sess.ID, UserID: sess.UserID, ExpiresAt: sess.ExpiresAt})
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, sessionKey(tokenHash), b, ttl).Err()
}

// Consume reads and deletes the session atomically, so a refresh token works only once.
func (s *SessionStore) Consume(ctx context.Context, tokenHash string) (out.Session, error) {
	raw, err := s.rdb.GetDel(ctx, sessionKey(tokenHash)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return out.Session{}, out.ErrSessionNotFound
	}
	if err != nil {
		return out.Session{}, fmt.Errorf("redis getdel: %w", err)
	}
	var v sessionValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return out.Session{}, fmt.Errorf("decode session: %w", err)
	}
	return out.Session{ID: v.ID, UserID: v.UserID, ExpiresAt: v.ExpiresAt}, nil
}

// Delete removes a session. Missing keys are not an error.
func (s *SessionStore) Delete(ctx context.Context, tokenHash string) error {
	return s.rdb.Del(ctx, sessionKey(tokenHash)).Err()
}
