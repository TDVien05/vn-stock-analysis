package dnse

import (
	"context"
	"slices"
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

func TestHoldKeepsCaughtCallersSpacedWhenItEnds(t *testing.T) {
	l := newLimiter(20) // 50ms apart
	l.mu.Lock()
	l.next = time.Now().Add(20 * time.Millisecond)
	l.mu.Unlock()
	done := make(chan time.Time, 3)
	for i := 0; i < 3; i++ { // three callers reserve slots 20, 70 and 120ms away
		go func() {
			_ = l.wait(context.Background())
			done <- time.Now()
		}()
	}
	time.Sleep(5 * time.Millisecond)
	l.hold(200 * time.Millisecond) // covers all three slots
	var got []time.Time
	for i := 0; i < 3; i++ {
		select {
		case at := <-done:
			got = append(got, at)
		case <-time.After(3 * time.Second):
			t.Fatal("a waiter never returned")
		}
	}
	slices.SortFunc(got, func(a, b time.Time) int { return a.Compare(b) })
	for i := 1; i < len(got); i++ {
		if d := got[i].Sub(got[i-1]); d < 35*time.Millisecond {
			t.Fatalf("callers %d and %d fired %v apart after the hold, want about 50ms", i-1, i, d)
		}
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
