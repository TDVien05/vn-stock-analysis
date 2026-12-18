package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequiresAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/watchlists", nil)
	w := httptest.NewRecorder()
	engine().ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", w.Code)
	}
}

func TestNotMyListIs404OnEveryRoute(t *testing.T) {
	for _, c := range []struct{ method, path, body string }{
		{"PATCH", "/api/v1/watchlists/theirs", `{"name":"x"}`},
		{"DELETE", "/api/v1/watchlists/theirs", ""},
		{"PUT", "/api/v1/watchlists/theirs/symbols/FPT", ""},
		{"DELETE", "/api/v1/watchlists/theirs/symbols/FPT", ""},
	} {
		if w := do(c.method, c.path, c.body); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"not_found"`) {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
}

func TestAddSymbolAndErrors(t *testing.T) {
	w := do("PUT", "/api/v1/watchlists/mine/symbols/FPT", "")
	var got watchlistDTO
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got.Symbols) != 1 || got.Symbols[0].Symbol != "FPT" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do("PUT", "/api/v1/watchlists/mine/symbols/ZZZ", ""); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), CodeUnknownSymbol) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do("POST", "/api/v1/watchlists", `not json`); w.Code != http.StatusBadRequest {
		t.Fatalf("%d", w.Code)
	}
	if w := do("DELETE", "/api/v1/watchlists/mine", ""); w.Code != http.StatusNoContent {
		t.Fatalf("%d", w.Code)
	}
}
