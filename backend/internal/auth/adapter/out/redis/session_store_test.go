package redis

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"stock-analysis/backend/internal/auth/port/out"
)

// Runs against a real Redis: set TEST_REDIS_ADDR (database 5 is used, only keys made here are touched).
func testClient(t *testing.T) *goredis.Client {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set")
	}
	rdb := goredis.NewClient(&goredis.Options{Addr: addr, DB: 5})
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func TestSessionConsumeGrace(t *testing.T) {
	rdb := testClient(t)
	ctx := context.Background()
	st := NewSessionStore(rdb)
	hash := "test-grace-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	t.Cleanup(func() { rdb.Del(ctx, sessionKey(hash)) })
	issued := time.Now().UTC().Truncate(time.Millisecond)
	require.NoError(t, st.Create(ctx, out.Session{ID: "s", UserID: "u", IssuedAt: issued, ExpiresAt: issued.Add(time.Hour)}, hash, time.Hour))

	got, err := st.Consume(ctx, hash)
	require.NoError(t, err)
	assert.Equal(t, "u", got.UserID)
	assert.True(t, got.IssuedAt.Equal(issued))
	first := rdb.PTTL(ctx, sessionKey(hash)).Val()
	assert.Greater(t, first, time.Duration(0))
	assert.LessOrEqual(t, first, ConsumeGrace, "first use cuts the life to the grace window")

	time.Sleep(50 * time.Millisecond)
	_, err = st.Consume(ctx, hash)
	require.NoError(t, err, "a second use inside the window succeeds")
	second := rdb.PTTL(ctx, sessionKey(hash)).Val()
	assert.Less(t, second, first, "and does not renew the window")

	require.NoError(t, st.Delete(ctx, hash))
	_, err = st.Consume(ctx, hash)
	assert.ErrorIs(t, err, out.ErrSessionNotFound, "logout still deletes")
}

func TestSessionConsumeNeverExtendsAndExpires(t *testing.T) {
	rdb := testClient(t)
	ctx := context.Background()
	st := NewSessionStore(rdb)
	hash := "test-short-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	t.Cleanup(func() { rdb.Del(ctx, sessionKey(hash)) })
	require.NoError(t, st.Create(ctx, out.Session{ID: "s", UserID: "u"}, hash, 800*time.Millisecond))

	_, err := st.Consume(ctx, hash)
	require.NoError(t, err)
	assert.LessOrEqual(t, rdb.PTTL(ctx, sessionKey(hash)).Val(), 800*time.Millisecond, "never longer than the natural life")

	time.Sleep(1000 * time.Millisecond)
	_, err = st.Consume(ctx, hash)
	assert.ErrorIs(t, err, out.ErrSessionNotFound)
}

func TestResetTokenIsSingleUse(t *testing.T) {
	rdb := testClient(t)
	ctx := context.Background()
	st := NewResetStore(rdb)
	hash := "test-reset-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	t.Cleanup(func() { rdb.Del(ctx, resetKey(hash)) })
	require.NoError(t, st.Save(ctx, hash, "user-1", time.Minute))

	id, err := st.Take(ctx, hash)
	require.NoError(t, err)
	assert.Equal(t, "user-1", id)
	_, err = st.Take(ctx, hash)
	assert.ErrorIs(t, err, out.ErrResetNotFound)
}
