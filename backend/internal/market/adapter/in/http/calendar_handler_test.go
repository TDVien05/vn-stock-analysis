package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/platform/httpx"
)

type fakeStatus struct{ s market.MarketStatus }

func (f fakeStatus) Status(context.Context) (market.MarketStatus, error) { return f.s, nil }

func TestMarketStatusEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{Log: log, Market: fakeMarket{}, Status: fakeStatus{market.MarketStatus{
		Open: true, Phase: market.PhaseContinuous, WorkingDay: true, NextWorkingDate: "2026-12-15",
	}}})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/market/status", nil))
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, `"open":true`) ||
		!strings.Contains(body, `"phase":"continuous"`) || !strings.Contains(body, `"nextWorkingDate":"2026-12-15"`) {
		t.Fatalf("%d %s", w.Code, body)
	}
}
