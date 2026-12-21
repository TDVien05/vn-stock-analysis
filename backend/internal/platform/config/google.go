package config

import (
	"fmt"
	"net/url"
	"strings"
)

// Google is "Sign in with Google" (OAuth 2.0 authorization code + PKCE). Both id and secret empty
// turns the feature off; only one of them set is a startup error.
type Google struct {
	GoogleClientID     string `envconfig:"GOOGLE_CLIENT_ID"`
	GoogleClientSecret string `envconfig:"GOOGLE_CLIENT_SECRET"`
	// Empty means APP_BASE_URL + /api/v1/auth/google/callback (set by validate).
	GoogleRedirectURL string `envconfig:"GOOGLE_REDIRECT_URL"`
}

// GoogleEnabled reports whether Sign in with Google is configured.
func (g Google) GoogleEnabled() bool { return g.GoogleClientID != "" }

func (g *Google) validate(appBaseURL string) error {
	if g.GoogleClientID == "" && g.GoogleClientSecret == "" {
		return nil
	}
	if g.GoogleClientID == "" || g.GoogleClientSecret == "" {
		return fmt.Errorf("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must be set together")
	}
	if g.GoogleRedirectURL == "" {
		g.GoogleRedirectURL = strings.TrimRight(appBaseURL, "/") + "/api/v1/auth/google/callback"
	}
	if u, err := url.Parse(g.GoogleRedirectURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("GOOGLE_REDIRECT_URL must be an http(s) URL")
	}
	return nil
}
