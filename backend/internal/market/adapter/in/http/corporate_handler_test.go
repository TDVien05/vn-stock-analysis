package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeCorporate struct {
	events []market.CorporateAction
	err    error
}

func (f fakeCorporate) Events(context.Context, string) ([]market.CorporateAction, time.Time, error) {
	return f.events, time.Date(2026, 12, 19, 1, 0, 0, 0, time.UTC), f.err
}

func corporateRouter(f fakeCorporate) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/stocks/:symbol/events", NewCorporateHandler(f, slog.Default()).Events)
	return r
}

func TestCorporateEventsResponse(t *testing.T) {
	f := fakeCorporate{events: []market.CorporateAction{{Symbol: "ACG", Name: "Dividend", ExDate: "2026-12-25", RecordDate: "2026-12-26", Description: "Payment"}}}
	w := httptest.NewRecorder()
	corporateRouter(f).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/stocks/acg/events", nil))
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %s", w.Code, body)
	}
	for _, want := range []string{`"symbol":"ACG"`, `"exDate":"2026-12-25"`, `"recordDate":"2026-12-26"`, `"processDate":null`, `"fetchedAt":"2026-12-19T01:00:00Z"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	w = httptest.NewRecorder()
	corporateRouter(fakeCorporate{}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/stocks/ACG/events", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"events":[]`) {
		t.Fatalf("empty list must be [] not null: %d %s", w.Code, w.Body)
	}
}

func TestCorporateEventsErrors(t *testing.T) {
	cases := []struct {
		err    error
		path   string
		status int
		code   string
	}{
		{market.ErrNoData, "/stocks/ACG/events", 404, "no_data"},
		{nil, "/stocks/A%20G/events", 400, "validation_error"},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		corporateRouter(fakeCorporate{err: c.err}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, c.path, nil))
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) {
			t.Fatalf("%s: %d %s", c.path, w.Code, w.Body)
		}
	}
}
