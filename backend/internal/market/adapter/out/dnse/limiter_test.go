package dnse

import (
	"context"
	"testing"
	"time"
)

func TestHoldAfterReservationDelaysSleepingCaller(t *testing.T) {
	l := newLimiter(1000)
	l.mu.Lock()
	l.next = time.Now().Add(30 * time.Millisecond) // the caller reserves a slot 30ms away
	l.mu.Unlock()
	done := make(chan time.Time, 1)
	go func() {
		_ = l.wait(context.Background())
		done <- time.Now()
	}()
	time.Sleep(10 * time.Millisecond) // the caller is asleep now
	holdEnd := time.Now().Add(150 * time.Millisecond)
	l.hold(150 * time.Millisecond)
	select {
	case got := <-done:
		if got.Before(holdEnd) {
			t.Fatalf("waiter fired %v before the hold ended", holdEnd.Sub(got))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter never returned")
	}
}

func TestWaitStopsOnContextCancelDuringHold(t *testing.T) {
	l := newLimiter(1000)
	l.hold(time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := l.wait(ctx); err == nil {
		t.Fatal("want context error")
	}
}

func TestWaitSpacesCallsEvenlyWithoutHold(t *testing.T) {
	l := newLimiter(50) // 20ms apart
	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := l.wait(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 35*time.Millisecond || d > 500*time.Millisecond {
		t.Fatalf("3 calls took %v, want about 40ms", d)
	}
}
