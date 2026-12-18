package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/platform/httpx"
)

type fakeMarket struct{}

func (fakeMarket) Index(_ context.Context, name string) (market.IndexSnapshot, error) {
	if name != "VNINDEX" {
		return market.IndexSnapshot{}, market.ErrNoData
	}
	return market.IndexSnapshot{Name: "VNINDEX", Value: 1300.5, Advancers: 10}, nil
}
func (fakeMarket) Series(context.Context, string, string, string) (market.Series, error) {
	return market.Series{Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D",
		Candles: []market.Candle{{Time: time.Unix(100, 0), Close: 1}}}, nil
}

func marketRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{Log: log, Market: fakeMarket{}})
	return r
}

func do(r http.Handler, method, path, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if mod != nil {
		mod(req)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestMarketEndpoints(t *testing.T) {
	r := marketRouter()
	w := do(r, http.MethodGet, "/api/v1/market/indices/vnindex", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"value":1300.5`)

	w = do(r, http.MethodGet, "/api/v1/market/indices/HNX30", "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), CodeNoData)

	w = do(r, http.MethodGet, "/api/v1/market/indices/bad-name!", "", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = do(r, http.MethodGet, "/api/v1/market/ohlc?type=INDEX&symbol=VNINDEX&resolution=1D", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"time":100`)

	w = do(r, http.MethodGet, "/api/v1/market/ohlc?type=INDEX&symbol=VNINDEX&resolution=2D", "", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
