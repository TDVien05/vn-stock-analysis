// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds every setting the API needs. Secrets come only from env.
type Config struct {
	AppEnv   string `envconfig:"APP_ENV" default:"development"`
	HTTPAddr string `envconfig:"HTTP_ADDR" default:":8080"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`

	DatabaseURL    string `envconfig:"DATABASE_URL" required:"true"`
	MigrateOnStart bool   `envconfig:"MIGRATE_ON_START" default:"true"`

	RedisAddr     string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	RedisPassword string `envconfig:"REDIS_PASSWORD"`
	RedisDB       int    `envconfig:"REDIS_DB" default:"0"`

	JWTSecret    string        `envconfig:"JWT_SECRET" required:"true"`
	JWTIssuer    string        `envconfig:"JWT_ISSUER" default:"stock-analysis"`
	AccessTTL    time.Duration `envconfig:"JWT_ACCESS_TTL" default:"15m"`
	RefreshTTL   time.Duration `envconfig:"JWT_REFRESH_TTL" default:"720h"`
	CookieSecure bool          `envconfig:"COOKIE_SECURE" default:"true"`
	CookieDomain string        `envconfig:"COOKIE_DOMAIN"`
	CORSOrigins  []string      `envconfig:"CORS_ALLOWED_ORIGINS" default:"http://localhost:3000"`
	// Peers allowed to say who the client is (X-Forwarded-For): the Next.js proxy in front of the API.
	// Default: loopback and private ranges, so a peer on the public internet can never spoof its IP.
	TrustedProxies []string      `envconfig:"TRUSTED_PROXIES" default:"127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"`
	LoginRateMax   int           `envconfig:"LOGIN_RATE_LIMIT" default:"10"`
	LoginRateSpan  time.Duration `envconfig:"LOGIN_RATE_WINDOW" default:"1m"`
	// Open sign-up. Set false to close it; existing accounts still work.
	RegistrationEnabled bool `envconfig:"REGISTRATION_ENABLED" default:"true"`

	// Watchlist limits per user. Symbols in watchlists get realtime data, so these keep one user from
	// taking every slot (the worker has its own total budget, see MARKET_STREAM_MAX_SYMBOLS).
	WatchlistMaxLists int `envconfig:"WATCHLIST_MAX_LISTS" default:"10"`
	WatchlistMaxItems int `envconfig:"WATCHLIST_MAX_ITEMS" default:"50"`

	// Optional first admin account, created at startup when it does not exist yet.
	SeedAdminEmail    string `envconfig:"SEED_ADMIN_EMAIL"`
	SeedAdminPassword string `envconfig:"SEED_ADMIN_PASSWORD"`
	SeedAdminName     string `envconfig:"SEED_ADMIN_NAME" default:"Admin"`

	// AI text (insight, news, journal) uses OpenRouter; journal images go to MinIO.
	LLM
	Storage
	Insight
	// News: TinyFish Search and Fetch, summarized with LLM_MODEL_CHAT.
	News
	// Trading journal limits.
	Journal
	// Virtual trading with play money.
	Paper
	// Price, volume and news alerts.
	Alert
	// Saved screener filters.
	Screener
	// Outgoing email (alerts now, account mail later).
	Mail
	// Sign in with Google.
	Google
}

// Load reads the configuration from the environment and validates it.
func Load() (Config, error) {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		return c, fmt.Errorf("load config: %w", err)
	}
	if len(c.JWTSecret) < 32 {
		return c, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if err := c.checkSecurity(); err != nil {
		return c, err
	}
	if c.WatchlistMaxLists < 1 || c.WatchlistMaxLists > 50 || c.WatchlistMaxItems < 1 || c.WatchlistMaxItems > 200 {
		return c, fmt.Errorf("WATCHLIST_MAX_LISTS must be 1-50 and WATCHLIST_MAX_ITEMS 1-200")
	}
	if err := c.Journal.validate(); err != nil {
		return c, err
	}
	if err := c.Paper.validate(); err != nil {
		return c, err
	}
	if err := c.Alert.validate(); err != nil {
		return c, err
	}
	if err := c.Screener.validate(); err != nil {
		return c, err
	}
	if err := c.Mail.validate(); err != nil {
		return c, err
	}
	if err := c.Google.validate(c.AppBaseURL); err != nil {
		return c, err
	}
	if err := c.News.validate(); err != nil {
		return c, err
	}
	return c, c.Insight.validate()
}
