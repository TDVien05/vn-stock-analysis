package application

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"stock-analysis/backend/internal/watchlist/domain"
	"time"
)

// fakeRepo keeps lists in memory and enforces ownership like the SQL does.
type fakeRepo struct {
	lists map[string]*domain.Watchlist
	seq   int
}

func newRepo() *fakeRepo { return &fakeRepo{lists: map[string]*domain.Watchlist{}} }

func (r *fakeRepo) owned(userID, id string) (*domain.Watchlist, error) {
	l, ok := r.lists[id]
	if !ok || l.UserID != userID {
		return nil, domain.ErrNotFound
	}
	return l, nil
}

func (r *fakeRepo) List(_ context.Context, userID string) ([]domain.Watchlist, error) {
	var out []domain.Watchlist
	for _, l := range r.lists {
		if l.UserID == userID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (r *fakeRepo) Get(_ context.Context, userID, id string) (domain.Watchlist, error) {
	l, err := r.owned(userID, id)
	if err != nil {
		return domain.Watchlist{}, err
	}
	return *l, nil
}

func (r *fakeRepo) Create(_ context.Context, userID, name string) (domain.Watchlist, error) {
	r.seq++
	l := &domain.Watchlist{ID: fmt.Sprint("l", r.seq), UserID: userID, Name: name, CreatedAt: time.Now()}
	r.lists[l.ID] = l
	return *l, nil
}

func (r *fakeRepo) Rename(_ context.Context, userID, id, name string) (domain.Watchlist, error) {
	l, err := r.owned(userID, id)
	if err != nil {
		return domain.Watchlist{}, err
	}
	l.Name = name
	return *l, nil
}

func (r *fakeRepo) Delete(_ context.Context, userID, id string) error {
	if _, err := r.owned(userID, id); err != nil {
		return err
	}
	delete(r.lists, id)
	return nil
}

func (r *fakeRepo) CountLists(_ context.Context, userID string) (int, error) {
	l, _ := r.List(context.Background(), userID)
	return len(l), nil
}

func (r *fakeRepo) AddItem(_ context.Context, userID, id, symbol string) (bool, error) {
	l, err := r.owned(userID, id)
	if err != nil || l.Has(symbol) {
		return false, err
	}
	l.Items = append(l.Items, domain.Item{Symbol: symbol})
	return true, nil
}

func (r *fakeRepo) RemoveItem(_ context.Context, userID, id, symbol string) (bool, error) {
	l, err := r.owned(userID, id)
	if err != nil {
		return false, err
	}
	for i, it := range l.Items {
		if it.Symbol == symbol {
			l.Items = append(l.Items[:i], l.Items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeRepo) WatchedCounts(context.Context) ([]domain.WatchedCount, error) {
	users := map[string]map[string]bool{}
	for _, l := range r.lists {
		for _, it := range l.Items {
			if users[it.Symbol] == nil {
				users[it.Symbol] = map[string]bool{}
			}
			users[it.Symbol][l.UserID] = true
		}
	}
	var out []domain.WatchedCount
	for s, u := range users {
		out = append(out, domain.WatchedCount{Symbol: s, Watchers: len(u)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out, nil
}

type fakeDir struct {
	listed map[string]bool
	err    error
}

func (d fakeDir) Exists(_ context.Context, s string) (bool, error) { return d.listed[s], d.err }

type fakePub struct{ last []domain.WatchedCount }

func (p *fakePub) Publish(_ context.Context, c []domain.WatchedCount) error { p.last = c; return nil }

func setup() (*Service, *fakePub) {
	pub := &fakePub{}
	dir := fakeDir{listed: map[string]bool{"FPT": true, "HPG": true, "VCB": true}}
	return NewService(newRepo(), dir, pub, Limits{MaxLists: 2, MaxItems: 2}, slog.New(slog.NewTextHandler(io.Discard, nil))), pub
}
