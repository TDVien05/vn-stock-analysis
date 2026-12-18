package application

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestTrackerCapsOrdersAndExpires(t *testing.T) {
	now := time.Now()
	q := &memQueue{reqs: map[string]time.Time{
		"AAA": now.Add(-1 * time.Minute),
		"BBB": now.Add(-2 * time.Minute),
		"CCC": now.Add(-3 * time.Minute),
		"OLD": now.Add(-time.Hour),
		"FPT": now, // static: never dynamic
	}}
	tr := NewTracker(q, 2, 30*time.Minute)
	got, err := tr.Dynamic(context.Background(), []string{"FPT"})
	if err != nil || !reflect.DeepEqual(got, []string{"AAA", "BBB"}) {
		t.Fatalf("got %v err=%v", got, err)
	}
	if _, ok := q.reqs["OLD"]; ok {
		t.Fatal("expired request should be forgotten")
	}
}
