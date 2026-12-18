package openrouter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func server(t *testing.T, status int, body string) (*httptest.Server, *map[string]any) {
	t.Helper()
	sent := &map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-test-key" {
			t.Errorf("path %q auth %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, sent)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, sent
}

func newClient(url string) *Client {
	return New(Config{APIKey: "sk-test-key", BaseURL: url, ModelChat: "vendor/chat-b", MaxOutputTokens: 8000, Timeout: 5 * time.Second})
}

func TestCompleteSendsPlainTextPromptsAndReadsUsage(t *testing.T) {
	srv, sent := server(t, 200, `{"model":"vendor/chat-b","choices":[{"finish_reason":"stop","message":{"content":"Ổn định."}}],"usage":{"prompt_tokens":50,"completion_tokens":20,"cost":0.001}}`)
	res, err := newClient(srv.URL).Complete(context.Background(), "SYS", "FACTS")
	if err != nil {
		t.Fatal(err)
	}
	if (*sent)["model"] != "vendor/chat-b" || (*sent)["max_tokens"] != float64(8000) || res.Text != "Ổn định." || res.CostUSD != 0.001 {
		t.Fatalf("%+v %+v", *sent, res)
	}
}

func TestNotConfiguredIsReportedNotAttempted(t *testing.T) {
	c := New(Config{BaseURL: "https://example.invalid"})
	if _, err := c.Complete(context.Background(), "s", "u"); c.Configured() || !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("got %v", err)
	}
}

func TestFailuresWrapErrFailed(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{
		"rate limited":       {429, `{"error":{"code":429,"message":"slow down"}}`},
		"error inside a 200": {200, `{"error":{"code":503,"message":"overloaded"}}`},
		"truncated":          {200, `{"choices":[{"finish_reason":"length","message":{"content":"x"}}]}`},
		"no choices":         {200, `{"choices":[]}`},
		"empty content":      {200, `{"choices":[{"finish_reason":"stop","message":{"content":"  "}}]}`},
	} {
		srv, _ := server(t, c.status, c.body)
		if _, err := newClient(srv.URL).Complete(context.Background(), "s", "u"); !errors.Is(err, ErrFailed) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTransportErrorNeverLeaksTheKeyOrPrompt(t *testing.T) {
	srv, _ := server(t, 200, "")
	url := srv.URL
	srv.Close()
	_, err := newClient(url).Complete(context.Background(), "SYSPROMPT", "USERPROMPT")
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("got %v", err)
	}
	for _, secret := range []string{"sk-test-key", "SYSPROMPT", "USERPROMPT"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error text leaks %q: %v", secret, err)
		}
	}
}

func TestOnlyHTTPSBaseURL(t *testing.T) {
	if ValidateBaseURL("https://openrouter.ai/api/v1") != nil {
		t.Fatal("https is fine")
	}
	for _, bad := range []string{"http://openrouter.ai/api/v1", "openrouter.ai", "", "ftp://x"} {
		if ValidateBaseURL(bad) == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}
