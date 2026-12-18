package bootstrap

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	marketapp "stock-analysis/backend/internal/market/application"
	market "stock-analysis/backend/internal/market/domain"
	paperpg "stock-analysis/backend/internal/paper/adapter/out/postgres"
	paper "stock-analysis/backend/internal/paper/application"
	paperdomain "stock-analysis/backend/internal/paper/domain"
	paperout "stock-analysis/backend/internal/paper/port/out"
	"stock-analysis/backend/internal/platform/config"
)

// paperMarket reads what the worker cached: the calendar and prices. It never calls DNSE.
type paperMarket struct {
	status   *marketapp.MarketStatus
	calendar *marketredis.CalendarCache
	stocks   *marketapp.StockQuery
}

func (p paperMarket) Session(ctx context.Context) (paperout.Session, error) {
	st, err := p.status.Status(ctx)
	if err != nil {
		return paperout.Session{}, err
	}
	// Continuous matching only: auctions have no price an order could take at once.
	return paperout.Session{Matching: st.Phase == market.PhaseContinuous, Phase: string(st.Phase),
		NextWorkingDate: st.NextWorkingDate}, nil
}

func (p paperMarket) WorkingDates(ctx context.Context) ([]string, error) {
	snap, err := p.calendar.GetCalendar(ctx)
	if errors.Is(err, market.ErrNoData) {
		return nil, paperdomain.ErrCalendarUnavailable
	}
	return snap.WorkingDates, err
}

// Last asks the stock query, which also queues an untracked symbol for the worker and keeps a held
// one tracked.
func (p paperMarket) Last(ctx context.Context, symbol string) (int64, time.Time, bool, error) {
	v, err := p.stocks.Stock(ctx, symbol)
	switch {
	case errors.Is(err, market.ErrNotTracked):
		return 0, time.Time{}, false, paperdomain.ErrUnknownSymbol
	case errors.Is(err, market.ErrNoData):
		return 0, time.Time{}, false, nil
	case err != nil:
		return 0, time.Time{}, false, err
	case v.Stats == nil || v.Stats.Price <= 0:
		return 0, time.Time{}, false, nil
	}
	// Market prices are in thousands of VND.
	return int64(math.Round(v.Stats.Price * 1000)), v.Stats.Time, true, nil
}

func newPaper(pool *pgxpool.Pool, rdb *goredis.Client, cfg config.Config, catalog *marketapp.CatalogService) *paper.Service {
	calendar := marketredis.NewCalendarCache(rdb)
	return paper.NewService(paperpg.NewRepository(pool), paperMarket{
		status:   marketapp.NewMarketStatus(calendar),
		calendar: calendar,
		stocks: marketapp.NewStockQuery(marketredis.NewStockCache(rdb)).
			WithTracking(catalog, marketredis.NewCatalog(rdb)),
	}, paper.Settings{InitialCash: cfg.PaperInitialCash, MaxOrders: cfg.PaperMaxOrders, MaxPriceAge: cfg.PaperMaxPriceAge}, nil)
}
