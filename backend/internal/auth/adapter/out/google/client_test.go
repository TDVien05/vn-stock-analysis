package google

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func idToken(payload string) string {
	return "e30." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".sig"
}

func TestAuthURL(t *testing.T) {
	c := New("cid", "sec", "http://localhost:3000/api/v1/auth/google/callback")
	u, err := url.Parse(c.AuthURL("st", "no", "ch"))
	require.NoError(t, err)
	assert.Equal(t, "accounts.google.com", u.Host)
	q := u.Query()
	assert.Equal(t, "cid", q.Get("client_id"))
	assert.Equal(t, "openid email profile", q.Get("scope"))
	assert.Equal(t, "S256", q.Get("code_challenge_method"))
	assert.Equal(t, "ch", q.Get("code_challenge"))
	assert.Equal(t, "no", q.Get("nonce"))
	assert.Equal(t, "st", q.Get("state"))
	assert.Equal(t, "select_account", q.Get("prompt"))
	assert.NotContains(t, u.RawQuery, "sec")
}

func TestExchange(t *testing.T) {
	var got url.Values
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		got = r.PostForm
		_, _ = w.Write([]byte(`{"id_token":"` + idToken(`{"iss":"accounts.google.com","aud":"cid","exp":4102444800,"nonce":"n","sub":"s1","email":"a@b.vn","email_verified":"true","name":"A"}`) + `"}`))
	}))
	defer srv.Close()
	c := New("cid", "sec", "https://app/cb")
	c.http, c.tokenURL = srv.Client(), srv.URL

	cl, err := c.Exchange(t.Context(), "the-code", "the-verifier")
	require.NoError(t, err)
	assert.Equal(t, "the-code", got.Get("code"))
	assert.Equal(t, "the-verifier", got.Get("code_verifier"))
	assert.Equal(t, "authorization_code", got.Get("grant_type"))
	assert.Equal(t, "s1", cl.Subject)
	assert.True(t, cl.EmailVerified, "string \"true\" is accepted")
	assert.Equal(t, "cid", cl.Audience)
}

func TestExchangeFailures(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"status":   func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(400) },
		"no token": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) },
		"too big": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"id_token":"` + string(make([]byte, maxBody)) + `"}`))
		},
		"bad jwt": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"id_token":"abc"}`)) },
	} {
		srv := httptest.NewTLSServer(h)
		c := New("cid", "sec", "https://app/cb")
		c.http, c.tokenURL = srv.Client(), srv.URL
		_, err := c.Exchange(t.Context(), "c", "v")
		assert.Error(t, err, name)
		srv.Close()
	}
}

func TestExchangeRefusesPlainHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("must not be called") }))
	defer srv.Close()
	c := New("cid", "sec", "https://app/cb")
	c.tokenURL = srv.URL
	_, err := c.Exchange(t.Context(), "c", "v")
	assert.Error(t, err)
}

func TestEmailVerifiedBool(t *testing.T) {
	cl, err := parseIDToken(idToken(`{"email_verified":true}`))
	require.NoError(t, err)
	assert.True(t, cl.EmailVerified)
	cl, err = parseIDToken(idToken(`{"email_verified":false}`))
	require.NoError(t, err)
	assert.False(t, cl.EmailVerified)
}
