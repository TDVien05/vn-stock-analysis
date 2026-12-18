package application

import (
	"slices"
	"sort"

	market "stock-analysis/backend/internal/market/domain"
)

// Plan says how every tracked symbol is served.
type Plan struct {
	// Realtime symbols are subscribed on the WebSocket: MARKET_SYMBOLS first, then watched symbols.
	Realtime []string
	// WatchedRealtime is the part of Realtime that comes from watchlists (not MARKET_SYMBOLS).
	WatchedRealtime []string
	// WatchedREST are watched symbols that did not fit the realtime budget; they are polled over REST only.
	WatchedREST []string
}

// Watched returns every watched symbol the plan tracks (realtime first).
func (p Plan) Watched() []string { return append(slices.Clone(p.WatchedRealtime), p.WatchedREST...) }

// PlanWatched splits watched symbols between realtime and REST-only.
//
// static (MARKET_SYMBOLS) always keeps its realtime slot. realtimeMax is the total WebSocket symbol
// budget (static included); watchedMax caps how many watched symbols are tracked at all. Watched
// symbols are ranked by number of watchers (more first), then alphabetically, so the result is the
// same on every run and does not depend on the order the data arrived in.
func PlanWatched(static []string, watched []market.WatchedSymbol, realtimeMax, watchedMax int) Plan {
	isStatic := make(map[string]bool, len(static))
	for _, s := range static {
		isStatic[s] = true
	}
	ranked := make([]market.WatchedSymbol, 0, len(watched))
	seen := map[string]bool{}
	for _, w := range watched {
		if isStatic[w.Symbol] || seen[w.Symbol] || !market.ValidSymbol(w.Symbol) || w.Watchers <= 0 {
			continue
		}
		seen[w.Symbol] = true
		ranked = append(ranked, w)
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Watchers != ranked[j].Watchers {
			return ranked[i].Watchers > ranked[j].Watchers
		}
		return ranked[i].Symbol < ranked[j].Symbol
	})
	if watchedMax >= 0 && len(ranked) > watchedMax {
		ranked = ranked[:watchedMax]
	}

	p := Plan{Realtime: slices.Clone(static)}
	for _, w := range ranked {
		if len(p.Realtime) < realtimeMax {
			p.Realtime = append(p.Realtime, w.Symbol)
			p.WatchedRealtime = append(p.WatchedRealtime, w.Symbol)
		} else {
			p.WatchedREST = append(p.WatchedREST, w.Symbol)
		}
	}
	return p
}
