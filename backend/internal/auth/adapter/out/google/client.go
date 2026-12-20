// Package google talks to Google's OAuth 2.0 / OpenID Connect endpoints (authorization code + PKCE).
// Docs: https://developers.google.com/identity/openid-connect/openid-connect
package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"stock-analysis/backend/internal/auth/port/out"
)

// Endpoints. Tests change them through the unexported fields of Client, never through config.
const (
	authEndpoint  = "https://accounts.google.com/o/oauth2/v2/auth"
	tokenEndpoint = "https://oauth2.googleapis.com/token"
)

const (
	requestTimeout = 10 * time.Second
	maxBody        = 64 << 10 // a token response is a few KB
)

// Client implements out.GoogleClient.
type Client struct {
	clientID, clientSecret, redirectURL string
	http                                *http.Client
	authURL, tokenURL                   string
}

var _ out.GoogleClient = (*Client)(nil)

// New returns a client for one OAuth client id.
func New(clientID, clientSecret, redirectURL string) *Client {
	return &Client{clientID: clientID, clientSecret: clientSecret, redirectURL: redirectURL,
		http: &http.Client{Timeout: requestTimeout}, authURL: authEndpoint, tokenURL: tokenEndpoint}
}

// AuthURL builds the consent-screen URL.
func (c *Client) AuthURL(state, nonce, codeChallenge string) string {
	q := url.Values{
		"client_id":             {c.clientID},
		"redirect_uri":          {c.redirectURL},
		"response_type":         {"code"},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	return c.authURL + "?" + q.Encode()
}

// Exchange trades the code for tokens (TLS only) and decodes the id_token claims.
func (c *Client) Exchange(ctx context.Context, code, codeVerifier string) (out.GoogleClaims, error) {
	if !strings.HasPrefix(c.tokenURL, "https://") {
		return out.GoogleClaims{}, errors.New("google token endpoint must be https")
	}
	form := url.Values{
		"code":          {code},
		"client_id":     {c.clientID},
		"client_secret": {c.clientSecret},
		"redirect_uri":  {c.redirectURL},
		"grant_type":    {"authorization_code"},
		"code_verifier": {codeVerifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return out.GoogleClaims{}, errors.New("build google token request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		// url.Error would carry the URL only, but keep the message minimal anyway.
		return out.GoogleClaims{}, errors.New("google token request failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return out.GoogleClaims{}, errors.New("google token response unreadable or too large")
	}
	if resp.StatusCode != http.StatusOK {
		return out.GoogleClaims{}, fmt.Errorf("google token endpoint answered %d", resp.StatusCode)
	}
	var tr struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.IDToken == "" {
		return out.GoogleClaims{}, errors.New("google token response has no id_token")
	}
	return parseIDToken(tr.IDToken)
}

// flexBool reads a JSON bool or the strings "true"/"false" (Google has sent both).
type flexBool bool

func (b *flexBool) UnmarshalJSON(raw []byte) error {
	switch strings.Trim(string(raw), `"`) {
	case "true":
		*b = true
	case "false", "null":
		*b = false
	default:
		return errors.New("not a bool")
	}
	return nil
}

// parseIDToken decodes the payload only. The token comes straight from Google's token endpoint over
// TLS, so the signature check may be skipped (OpenID Connect Core 3.1.3.7, item 6).
func parseIDToken(token string) (out.GoogleClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return out.GoogleClaims{}, errors.New("id_token is not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return out.GoogleClaims{}, errors.New("id_token payload is not base64url")
	}
	var c struct {
		Iss           string   `json:"iss"`
		Aud           string   `json:"aud"`
		Exp           int64    `json:"exp"`
		Nonce         string   `json:"nonce"`
		Sub           string   `json:"sub"`
		Email         string   `json:"email"`
		EmailVerified flexBool `json:"email_verified"`
		Name          string   `json:"name"`
	}
	if err := json.Unmarshal(payload, &c); err != nil {
		return out.GoogleClaims{}, errors.New("id_token payload is not valid")
	}
	return out.GoogleClaims{Issuer: c.Iss, Audience: c.Aud, ExpiresAt: time.Unix(c.Exp, 0), Nonce: c.Nonce,
		Subject: c.Sub, Email: c.Email, EmailVerified: bool(c.EmailVerified), Name: c.Name}, nil
}
