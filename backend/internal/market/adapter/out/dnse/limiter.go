package dnse

import (
	"context"
	"sync"
	"time"
)

// limiter spaces calls evenly (one shared instance per process). Multi-instance sharing via Redis is
// a later step; run a single worker for DNSE meanwhile (CLAUDE.md).
type limiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
	holdEnd  time.Time // end of the latest hold, so a caller already asleep cannot fire inside it
}

func newLimiter(perSecond float64) *limiter {
	return &limiter{interval: time.Duration(float64(time.Second) / perSecond)}
}

// hold lets no new call start for d: a rate-limit answer concerns every caller, not only the one that got it.
func (l *limiter) hold(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	at := time.Now().Add(d)
	if at.After(l.next) {
		l.next = at
	}
	if at.After(l.holdEnd) {
		l.holdEnd = at
	}
}

func (l *limiter) wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	at := l.next
	if at.Before(now) {
		at = now
	}
	l.next = at.Add(l.interval)
	l.mu.Unlock()
	for {
		t := time.NewTimer(time.Until(at))
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		}
		// A hold set while we slept covers this slot: take a new slot after it, so the callers it
		// caught stay spaced out instead of firing together when it ends.
		l.mu.Lock()
		if !time.Now().Before(l.holdEnd) {
			l.mu.Unlock()
			return nil
		}
		at = l.next
		if at.Before(l.holdEnd) {
			at = l.holdEnd
		}
		l.next = at.Add(l.interval)
		l.mu.Unlock()
	}
}
