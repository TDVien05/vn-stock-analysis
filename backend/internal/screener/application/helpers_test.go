package application

import (
	"context"
	"sort"
	"strconv"
	"time"

	"stock-analysis/backend/internal/screener/domain"
)

// fakeRepo follows the SQL rules: per-user data, unique (user, name), 404 for others' ids.
type fakeRepo struct {
	filters []domain.Filter
	seq     int
}

func (r *fakeRepo) List(_ context.Context, userID string) ([]domain.Filter, error) {
	out := []domain.Filter{}
	for _, f := range r.filters {
		if f.UserID == userID {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *fakeRepo) Count(ctx context.Context, userID string) (int, error) {
	l, _ := r.List(ctx, userID)
	return len(l), nil
}

func (r *fakeRepo) Create(_ context.Context, f domain.Filter) (domain.Filter, error) {
	for _, o := range r.filters {
		if o.UserID == f.UserID && o.Name == f.Name {
			return domain.Filter{}, domain.ErrNameTaken
		}
	}
	r.seq++
	f.ID, f.CreatedAt = "f"+strconv.Itoa(r.seq), time.Unix(int64(r.seq), 0)
	r.filters = append(r.filters, f)
	return f, nil
}

func (r *fakeRepo) Delete(_ context.Context, userID, id string) error {
	for i, f := range r.filters {
		if f.ID == id && f.UserID == userID {
			r.filters = append(r.filters[:i], r.filters[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}
