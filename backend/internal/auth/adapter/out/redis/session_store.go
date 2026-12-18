// Package redis holds Redis-backed adapters: refresh-token sessions and password reset tokens.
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
	IssuedAt  time.Time `json:"issuedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func sessionKey(tokenHash string) string { return "sess:" + tokenHash }

// Create saves a session with a TTL.
func (s *SessionStore) Create(ctx context.Context, sess out.Session, tokenHash string, ttl time.Duration) error {
	b, err := json.Marshal(sessionValue{ID: sess.ID, UserID: sess.UserID, IssuedAt: sess.IssuedAt, ExpiresAt: sess.ExpiresAt})
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, sessionKey(tokenHash), b, ttl).Err()
}

// ConsumeGrace is how long a refresh token still works after its first use. A reload or a second tab
// that sends the old cookie while /auth/refresh is in flight then gets a session instead of a sign-out.
// Trade-off: a stolen token can be replayed for this long after the owner rotated it.
const ConsumeGrace = 30 * time.Second

// Read the session; if more than the grace is left, cut the TTL to the grace. A key whose TTL is already
// within the grace has been used (or is about to expire) and is left alone, so later uses never renew it.
var consumeScript = goredis.NewScript(`
local v = redis.call('GET', KEYS[1])
if not v then return false end
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 or ttl > tonumber(ARGV[1]) then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return v`)

// Consume reads the session atomically and starts the grace window (see ConsumeGrace).
func (s *SessionStore) Consume(ctx context.Context, tokenHash string) (out.Session, error) {
	raw, err := consumeScript.Run(ctx, s.rdb, []string{sessionKey(tokenHash)}, ConsumeGrace.Milliseconds()).Text()
	if errors.Is(err, goredis.Nil) {
		return out.Session{}, out.ErrSessionNotFound
	}
	if err != nil {
		return out.Session{}, fmt.Errorf("redis consume: %w", err)
	}
	var v sessionValue
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return out.Session{}, fmt.Errorf("decode session: %w", err)
	}
	return out.Session{ID: v.ID, UserID: v.UserID, IssuedAt: v.IssuedAt, ExpiresAt: v.ExpiresAt}, nil
}

// Delete removes a session. Missing keys are not an error.
func (s *SessionStore) Delete(ctx context.Context, tokenHash string) error {
	return s.rdb.Del(ctx, sessionKey(tokenHash)).Err()
}
