package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	marketapp "stock-analysis/backend/internal/market/application"
	marketdomain "stock-analysis/backend/internal/market/domain"
	watchlist "stock-analysis/backend/internal/watchlist/application"
	watchlistdomain "stock-analysis/backend/internal/watchlist/domain"
	"time"
)

// catalogDirectory lets the watchlist feature check symbols against the market feature's listing
// without importing it: this adapter lives here, where features are wired together.
type catalogDirectory struct{ c *marketapp.CatalogService }

func (d catalogDirectory) Exists(ctx context.Context, symbol string) (bool, error) {
	_, err := d.c.Lookup(ctx, symbol)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, marketdomain.ErrNoData):
		// Lookup cannot tell "not listed" from "no listing yet"; ask the search for the listing's state.
		if _, serr := d.c.Search(ctx, marketdomain.CatalogFilter{PageSize: 1}); serr != nil {
			return false, watchlistdomain.ErrCatalogUnavailable
		}
		return false, nil
	default:
		return false, err
	}
}

// reconcileWatched publishes the watched symbols at start and every few minutes, so the worker
// recovers from a lost publish or a Redis restart.
func reconcileWatched(ctx context.Context, svc *watchlist.Service, log *slog.Logger) {
	do := func() {
		if err := svc.Reconcile(ctx); err != nil && ctx.Err() == nil {
			log.Error("reconcile watched symbols failed", "err", err)
		}
	}
	do()
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			do()
		}
	}
}
