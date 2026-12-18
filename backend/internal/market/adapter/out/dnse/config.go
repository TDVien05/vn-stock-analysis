package dnse

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Environment selects the default hosts.
const (
	EnvSandbox    = "sandbox"
	EnvProduction = "production"
)

var defaultHosts = map[string]struct{ rest, ws string }{
	EnvSandbox:    {"https://sb-openapi.dnse.com.vn", "wss://ws-sb-openapi.dnse.com.vn"},
	EnvProduction: {"https://openapi.dnse.com.vn", "wss://ws-openapi.dnse.com.vn"},
}

// Config is read only from env. Credentials are never logged or returned to the frontend.
type Config struct {
	Env        string `envconfig:"DNSE_ENV" default:"sandbox"`
	BaseURL    string `envconfig:"DNSE_BASE_URL"` // overrides the host of Env (HTTPS only)
	WSURL      string `envconfig:"DNSE_WS_URL"`   // overrides the streaming host (wss only)
	APIKey     string `envconfig:"DNSE_API_KEY"`
	APISecret  string `envconfig:"DNSE_API_SECRET"`
	APIVersion string `envconfig:"DNSE_API_VERSION" default:"2026-07-23"`
	DateHeader string `envconfig:"DNSE_DATE_HEADER" default:"Date"`

	// Network posture DNSE may require: egress proxy / VPN route, private CA, timeouts.
	ProxyURL string        `envconfig:"DNSE_PROXY_URL"`
	CAFile   string        `envconfig:"DNSE_CA_FILE"`
	Timeout  time.Duration `envconfig:"DNSE_HTTP_TIMEOUT" default:"30s"`

	// Client-side limits. Keep below the DNSE published limits (OHLC: 50,000/hour per key).
	RatePerSecond float64 `envconfig:"DNSE_RATE_PER_SECOND" default:"5"`
	MaxRetries    int     `envconfig:"DNSE_MAX_RETRIES" default:"3"`
}

// LoadConfig reads DNSE_* variables and validates them. It is separate from the API config so the
// API can run without DNSE credentials.
func LoadConfig() (Config, error) {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		return c, fmt.Errorf("load dnse config: %w", err)
	}
	return c, c.normalize()
}

func (c *Config) normalize() error {
	c.Env = strings.ToLower(strings.TrimSpace(c.Env))
	hosts, ok := defaultHosts[c.Env]
	if !ok {
		return fmt.Errorf("DNSE_ENV must be %q or %q", EnvSandbox, EnvProduction)
	}
	if c.BaseURL == "" {
		c.BaseURL = hosts.rest
	}
	if c.WSURL == "" {
		c.WSURL = hosts.ws
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	if err := requireScheme(c.BaseURL, "https", "DNSE_BASE_URL"); err != nil {
		return err
	}
	if err := requireScheme(c.WSURL, "wss", "DNSE_WS_URL"); err != nil {
		return err
	}
	if c.ProxyURL != "" {
		if _, err := url.Parse(c.ProxyURL); err != nil {
			return fmt.Errorf("DNSE_PROXY_URL is not a valid URL")
		}
	}
	if c.RatePerSecond <= 0 {
		return fmt.Errorf("DNSE_RATE_PER_SECOND must be positive")
	}
	if c.MaxRetries < 0 {
		return fmt.Errorf("DNSE_MAX_RETRIES must not be negative")
	}
	if c.DateHeader == "" {
		c.DateHeader = "Date"
	}
	return nil
}

// RequireCredentials checks the key and secret are set.
func (c Config) RequireCredentials() error {
	if c.APIKey == "" || c.APISecret == "" {
		return fmt.Errorf("DNSE_API_KEY and DNSE_API_SECRET must be set")
	}
	return nil
}

func requireScheme(raw, scheme, name string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme != scheme {
		return fmt.Errorf("%s must be a %s:// URL (TLS is mandatory)", name, scheme)
	}
	return nil
}
