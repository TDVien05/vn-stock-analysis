package application

import (
	"context"
	"errors"
	"testing"

	"stock-analysis/backend/internal/screener/domain"
)

var ok = domain.Criteria{MarketID: "STO"}

func TestCreateValidatesAndNormalizes(t *testing.T) {
	s, ctx := NewService(&fakeRepo{}, 5), context.Background()
	for _, c := range []struct {
		name string
		crit domain.Criteria
		want error
	}{
		{"", ok, domain.ErrInvalidName},
		{"x", domain.Criteria{}, domain.ErrInvalidCriteria},
		{"x", domain.Criteria{MarketID: "XX"}, domain.ErrInvalidCriteria},
	} {
		if _, err := s.Create(ctx, "u1", c.name, c.crit); !errors.Is(err, c.want) {
			t.Errorf("%q %+v: %v", c.name, c.crit, err)
		}
	}
	f, err := s.Create(ctx, "u1", "  Blue chips ", domain.Criteria{MarketID: "sto"})
	if err != nil || f.Name != "Blue chips" || f.Criteria.MarketID != "STO" || f.UserID != "u1" {
		t.Fatalf("%+v %v", f, err)
	}
}

func TestNameUniquePerUserAndLimit(t *testing.T) {
	s, ctx := NewService(&fakeRepo{}, 2), context.Background()
	if _, err := s.Create(ctx, "u1", "a", ok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "u1", "a", ok); !errors.Is(err, domain.ErrNameTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := s.Create(ctx, "u2", "a", ok); err != nil { // another user may reuse the name
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "u1", "b", ok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "u1", "c", ok); !errors.Is(err, domain.ErrTooManyFilters) {
		t.Fatalf("limit: %v", err)
	}
	if _, err := s.Create(ctx, "u2", "c", ok); err != nil { // the limit is per user
		t.Fatal(err)
	}
}

func TestListAndDeleteAreOwnerOnly(t *testing.T) {
	s, ctx := NewService(&fakeRepo{}, 5), context.Background()
	f, _ := s.Create(ctx, "u1", "a", ok)
	if l, _ := s.List(ctx, "u2"); len(l) != 0 {
		t.Fatalf("u2 sees %v", l)
	}
	if err := s.Delete(ctx, "u2", f.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user's delete: %v", err)
	}
	if err := s.Delete(ctx, "u1", "nope"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
	if err := s.Delete(ctx, "u1", f.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.List(ctx, "u1"); len(l) != 0 {
		t.Fatalf("after delete %v", l)
	}
}
