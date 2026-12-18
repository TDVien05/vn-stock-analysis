package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	alertpg "stock-analysis/backend/internal/alert/adapter/out/postgres"
	alertredis "stock-analysis/backend/internal/alert/adapter/out/redis"
	alert "stock-analysis/backend/internal/alert/application"
	alertdomain "stock-analysis/backend/internal/alert/domain"
	authpg "stock-analysis/backend/internal/auth/adapter/out/postgres"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	marketapp "stock-analysis/backend/internal/market/application"
	marketdomain "stock-analysis/backend/internal/market/domain"
	news "stock-analysis/backend/internal/news/application"
	newsdomain "stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/mail"
	watchlistdomain "stock-analysis/backend/internal/watchlist/domain"
)

// alertSymbols checks alert tickers against the market listing.
type alertSymbols struct{ d catalogDirectory }

func (a alertSymbols) Exists(ctx context.Context, symbol string) (bool, error) {
	ok, err := a.d.Exists(ctx, symbol)
	if errors.Is(err, watchlistdomain.ErrCatalogUnavailable) {
		return false, alertdomain.ErrCatalogUnavailable
	}
	return ok, err
}

// alertMarket reads what the worker cached. It never calls DNSE and does not queue symbols: active
// alerts reach the worker through the mkt:alerted set.
type alertMarket struct {
	stocks *marketredis.StockCache
	series *marketredis.MarketCache
}

func (m alertMarket) Quote(ctx context.Context, symbol string) (alertdomain.Quote, bool) {
	v, err := m.stocks.GetStock(ctx, symbol)
	if err != nil || v.Stats == nil || v.Stats.Price <= 0 {
		return alertdomain.Quote{}, false
	}
	s := v.Stats
	return alertdomain.Quote{Last: s.Price, High: s.High, Low: s.Low, Volume: s.TotalVolume, Time: s.Time}, true
}

func (m alertMarket) DailyVolumes(ctx context.Context, symbol string) ([]alertdomain.DayVolume, error) {
	s, err := m.series.GetSeries(ctx, "STOCK", symbol, "1D")
	if errors.Is(err, marketdomain.ErrNoData) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]alertdomain.DayVolume, len(s.Candles))
	for i, c := range s.Candles {
		out[i] = alertdomain.DayVolume{Day: alertdomain.Day(c.Time), Volume: c.Volume}
	}
	return out, nil
}

// alertNews finds important articles: a high-impact title that names the symbol or its company.
type alertNews struct {
	svc   *news.Service
	names newsSymbols
}

func (n alertNews) Important(ctx context.Context, symbol string) ([]alertdomain.Article, error) {
	company, err := n.names.Name(ctx, symbol)
	if err != nil {
		return nil, err
	}
	d, err := n.svc.Articles(ctx, symbol)
	switch {
	case errors.Is(err, newsdomain.ErrNotConfigured), errors.Is(err, newsdomain.ErrQuota), errors.Is(err, newsdomain.ErrBusy):
		return nil, alertdomain.ErrNewsUnavailable
	case err != nil && !errors.Is(err, newsdomain.ErrNoNews):
		return nil, err
	}
	var out []alertdomain.Article
	for _, a := range d.Articles {
		if newsdomain.ImpactOf(a.Title) == newsdomain.ImpactHigh && newsdomain.Mentions(a.Title, symbol, company) {
			out = append(out, alertdomain.Article{Title: a.Title, URL: a.URL, PublishedAt: a.PublishedAt})
		}
	}
	return out, nil
}

// alertContacts looks up where a user's email goes.
type alertContacts struct{ users *authpg.UserRepository }

func (c alertContacts) Email(ctx context.Context, userID string) (string, error) {
	u, err := c.users.FindByID(ctx, userID)
	return u.Email, err
}

func newAlert(pool *pgxpool.Pool, rdb *goredis.Client, cfg config.Config, catalog *marketapp.CatalogService,
	newsSvc *news.Service, users *authpg.UserRepository, mailer *mail.Client, log *slog.Logger) *alert.Service {
	return alert.NewService(alert.Deps{
		Repo:     alertpg.NewRepository(pool),
		Symbols:  alertSymbols{catalogDirectory{catalog}},
		Pub:      alertredis.NewPublisher(rdb),
		Market:   alertMarket{marketredis.NewStockCache(rdb), marketredis.NewMarketCache(rdb)},
		News:     alertNews{newsSvc, newsSymbols{catalog}},
		Contacts: alertContacts{users},
		Mailer:   mailer,
		Cfg:      alert.Settings{Max: cfg.AlertMax, NewsMaxSymbols: cfg.AlertNewsMaxSymbols, AppURL: cfg.AppBaseURL},
		Log:      log,
	})
}

// runAlerts starts the alert loops; they stop with ctx.
func runAlerts(ctx context.Context, svc *alert.Service, cfg config.Alert, log *slog.Logger) {
	go loop(ctx, log, "alert evaluate", 0, cfg.AlertInterval, time.Minute, svc.Evaluate)
	// Its own loop: a slow mail server must not hold up price alerts.
	go loop(ctx, log, "alert emails", 0, time.Minute, 6*time.Minute, svc.DeliverEmails)
	go loop(ctx, log, "alert reconcile", 0, 5*time.Minute, 30*time.Second, svc.Reconcile)
	if cfg.AlertNewsInterval > 0 {
		go loop(ctx, log, "alert news", time.Minute, cfg.AlertNewsInterval, 10*time.Minute, svc.EvaluateNews)
	}
}

// loop runs fn after `first`, then every `every`, until ctx ends. Passes run one after another so they
// never overlap, each with its own timeout. A panic is logged with its stack and the loop goes on.
func loop(ctx context.Context, log *slog.Logger, name string, first, every, timeout time.Duration, fn func(context.Context) error) {
	run := func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error(name+" panicked", "panic", r, "stack", string(debug.Stack()))
			}
		}()
		pass, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		if err := fn(pass); err != nil && ctx.Err() == nil {
			log.Error(name+" failed", "err", err)
		}
	}
	wait := func(d time.Duration) bool {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
			return true
		}
	}
	if !wait(first) {
		return
	}
	for {
		run()
		if !wait(every) {
			return
		}
	}
}
