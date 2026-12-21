// Package bootstrap wires adapters into use cases and runs the API server.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"stock-analysis/backend/db"
	alerthttp "stock-analysis/backend/internal/alert/adapter/in/http"
	authhttp "stock-analysis/backend/internal/auth/adapter/in/http"
	authgoogle "stock-analysis/backend/internal/auth/adapter/out/google"
	authpg "stock-analysis/backend/internal/auth/adapter/out/postgres"
	authredis "stock-analysis/backend/internal/auth/adapter/out/redis"
	"stock-analysis/backend/internal/auth/adapter/out/security"
	auth "stock-analysis/backend/internal/auth/application"
	"stock-analysis/backend/internal/auth/port/in"
	insighthttp "stock-analysis/backend/internal/insight/adapter/in/http"
	journalhttp "stock-analysis/backend/internal/journal/adapter/in/http"
	markethttp "stock-analysis/backend/internal/market/adapter/in/http"
	marketpg "stock-analysis/backend/internal/market/adapter/out/postgres"
	marketredis "stock-analysis/backend/internal/market/adapter/out/redis"
	marketapp "stock-analysis/backend/internal/market/application"
	newshttp "stock-analysis/backend/internal/news/adapter/in/http"
	paperhttp "stock-analysis/backend/internal/paper/adapter/in/http"
	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/httpx"
	"stock-analysis/backend/internal/platform/mail"
	platformpg "stock-analysis/backend/internal/platform/postgres"
	platformredis "stock-analysis/backend/internal/platform/redis"
	screenerhttp "stock-analysis/backend/internal/screener/adapter/in/http"
	screenerpg "stock-analysis/backend/internal/screener/adapter/out/postgres"
	screener "stock-analysis/backend/internal/screener/application"
	watchlisthttp "stock-analysis/backend/internal/watchlist/adapter/in/http"
	watchlistpg "stock-analysis/backend/internal/watchlist/adapter/out/postgres"
	watchlistredis "stock-analysis/backend/internal/watchlist/adapter/out/redis"
	watchlist "stock-analysis/backend/internal/watchlist/application"
	"strings"
	"time"
)

// NewLogger returns a JSON slog logger at the configured level.
func NewLogger(level string) *slog.Logger {
	var l slog.Level
	if err := l.UnmarshalText([]byte(strings.ToUpper(level))); err != nil {
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

type redisPinger struct{ rdb *goredis.Client }

func (p redisPinger) Ping(ctx context.Context) error { return p.rdb.Ping(ctx).Err() }

// RunAPI starts the HTTP server and blocks until ctx is cancelled, then shuts down gracefully.
func RunAPI(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if cfg.MigrateOnStart {
		sub, err := fs.Sub(db.Migrations, "migrations")
		if err != nil {
			return err
		}
		if err := platformpg.Migrate(sub, cfg.DatabaseURL); err != nil {
			return err
		}
		log.Info("migrations applied")
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	rdb := goredis.NewClient(&goredis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
	defer rdb.Close()

	mailer := mail.New(mail.Config{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, From: cfg.SMTPFrom,
	})
	if !mailer.Configured() {
		log.Info("email disabled: SMTP_HOST is not set")
	}
	users := authpg.NewUserRepository(pool)
	authSvc := auth.NewService(
		users,
		authredis.NewSessionStore(rdb),
		security.NewBcryptHasher(0),
		security.NewJWTIssuer(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTTL),
		cfg.RefreshTTL,
	).WithReset(auth.ResetDeps{
		Mailer: mailer, Tokens: authredis.NewResetStore(rdb), Limiter: platformredis.NewRateLimiter(rdb),
		AppURL: cfg.AppBaseURL, Log: log,
	})

	var googleSignIn in.GoogleSignIn // stays nil while the feature is off
	if cfg.GoogleEnabled() {
		authSvc.WithGoogle(auth.GoogleDeps{
			Client:   authgoogle.New(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL),
			States:   authredis.NewGoogleStateStore(rdb),
			ClientID: cfg.GoogleClientID, RegistrationEnabled: cfg.RegistrationEnabled,
		})
		googleSignIn = authSvc
	} else {
		log.Info("google sign-in disabled: GOOGLE_CLIENT_ID is not set")
	}

	if created, err := authSvc.EnsureAdmin(ctx, cfg.SeedAdminEmail, cfg.SeedAdminPassword, cfg.SeedAdminName); err != nil {
		return err
	} else if created {
		log.Info("seed admin account created")
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	catalog := marketredis.NewCatalog(rdb)
	catalogSvc := marketapp.NewCatalogService(catalog)
	router := httpx.NewEngine(httpx.EngineOptions{
		Log:            log,
		CORSOrigins:    cfg.CORSOrigins,
		TrustedProxies: cfg.TrustedProxies,
		Ready:          map[string]httpx.Pinger{"postgres": pool, "redis": redisPinger{rdb}},
	})
	v1 := router.Group("/api/v1")
	authhttp.Routes(v1, authhttp.Deps{
		Log:           log,
		Auth:          authSvc,
		RateLimiter:   platformredis.NewRateLimiter(rdb),
		Cookie:        authhttp.CookieOptions{Secure: cfg.CookieSecure, Domain: cfg.CookieDomain},
		LoginRateMax:  cfg.LoginRateMax,
		LoginRateSpan: cfg.LoginRateSpan,

		RegistrationEnabled: cfg.RegistrationEnabled,
		Google:              googleSignIn,
	})
	marketQuery := marketapp.NewQuery(marketredis.NewMarketCache(rdb))
	marketStatus := marketapp.NewMarketStatus(marketredis.NewCalendarCache(rdb))
	streamingQuery := marketapp.NewStreaming(marketredis.NewWatch(rdb))
	stockQuery := marketapp.NewStockQuery(marketredis.NewStockCache(rdb)).
		WithTracking(catalogSvc, catalog).WithDailySeries(marketredis.NewMarketCache(rdb))
	companyStore, companyCache := marketpg.NewCompanyRepository(pool), marketredis.NewCompanyCache(rdb)
	companyQuery := marketapp.NewCompanyService(companyStore, companyCache)
	markethttp.Routes(v1, markethttp.Deps{
		Log:           log,
		Market:        marketQuery,
		Feed:          marketapp.NewFeed(marketredis.NewMarketEvents(ctx, rdb)),
		Stocks:        stockQuery,
		Catalog:       catalogSvc,
		Streaming:     streamingQuery,
		Board:         marketapp.NewBoardService(catalogSvc, marketredis.NewEODStore(rdb), stockQuery, streamingQuery).WithCompanies(companyQuery),
		Status:        marketStatus,
		Corporate:     marketapp.NewCorporateQuery(marketredis.NewCorporateCache(rdb)),
		Company:       companyQuery,
		CompanyImport: marketapp.NewCompanyImporter(companyStore, companyCache, catalogSvc, log),
		Auth:          authhttp.RequireAuth(authSvc),
		Admin:         authhttp.RequireAdmin(),
		UserID:        authhttp.UserID,
	})

	watchSvc := watchlist.NewService(
		watchlistpg.NewRepository(pool),
		catalogDirectory{catalogSvc},
		watchlistredis.NewPublisher(rdb),
		watchlist.Limits{MaxLists: cfg.WatchlistMaxLists, MaxItems: cfg.WatchlistMaxItems},
		log,
	)
	watchlisthttp.Routes(v1, watchlisthttp.Deps{
		Log:    log,
		UC:     watchSvc,
		Auth:   authhttp.RequireAuth(authSvc),
		UserID: authhttp.UserID,
	})
	go reconcileWatched(ctx, watchSvc, log)

	chat, err := newChatClient(cfg.LLM)
	if err != nil {
		return err
	}
	insightSvc, err := newInsight(pool, rdb, cfg, chat, marketQuery, stockQuery, marketStatus, log)
	if err != nil {
		return err
	}
	insighthttp.Routes(v1, insighthttp.Deps{
		Log:         log,
		Analyst:     insightSvc,
		Auth:        authhttp.RequireAuth(authSvc),
		IsAdmin:     authhttp.IsAdmin,
		UserID:      authhttp.UserID,
		RateLimiter: platformredis.NewRateLimiter(rdb),
		RateMax:     cfg.InsightRateMax,
		RateWin:     cfg.InsightRateWin,
	})

	newsSvc, err := newNews(pool, rdb, cfg, chat, catalogSvc, log)
	if err != nil {
		return err
	}
	go cleanNews(ctx, pool, cfg.News, log)
	newshttp.Routes(v1, newshttp.Deps{
		Log:            log,
		News:           newsSvc,
		Auth:           authhttp.RequireAuth(authSvc),
		UserID:         authhttp.UserID,
		RateLimiter:    platformredis.NewRateLimiter(rdb),
		ListRateMax:    cfg.NewsRateMax,
		SummaryRateMax: cfg.NewsSummaryRateMax,
		RateWin:        cfg.NewsRateWin,
	})

	alertSvc := newAlert(pool, rdb, cfg, catalogSvc, newsSvc, users, mailer, log)
	alerthttp.Routes(v1, alerthttp.Deps{
		Log:          log,
		UC:           alertSvc,
		Auth:         authhttp.RequireAuth(authSvc),
		UserID:       authhttp.UserID,
		EmailEnabled: mailer.Configured(),
		Max:          cfg.AlertMax,
	})
	runAlerts(ctx, alertSvc, cfg.Alert, log)

	screenerhttp.Routes(v1, screenerhttp.Deps{
		Log:    log,
		UC:     screener.NewService(screenerpg.NewRepository(pool), cfg.ScreenerMaxFilters),
		Auth:   authhttp.RequireAuth(authSvc),
		UserID: authhttp.UserID,
		Max:    cfg.ScreenerMaxFilters,
	})

	paperhttp.Routes(v1, paperhttp.Deps{
		Log:    log,
		UC:     newPaper(pool, rdb, cfg, catalogSvc),
		Auth:   authhttp.RequireAuth(authSvc),
		UserID: authhttp.UserID,
	})

	journalSvc, err := newJournal(pool, rdb, cfg, chat, catalogSvc, log)
	if err != nil {
		return err
	}
	journalhttp.Routes(v1, journalhttp.Deps{
		Log:           log,
		UC:            journalSvc,
		Auth:          authhttp.RequireAuth(authSvc),
		UserID:        authhttp.UserID,
		RateLimiter:   platformredis.NewRateLimiter(rdb),
		ReviewRateMax: cfg.JournalReviewMax,
		RateWin:       cfg.JournalRateWin,
		MaxImageBytes: int64(cfg.JournalMaxImageMB) << 20,
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	log.Info("shutting down")
	return srv.Shutdown(shutdownCtx)
}
