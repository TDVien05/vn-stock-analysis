package dnse

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// A 429 that survives the client's retries reaches the callers as market.ErrRateLimited.
func TestOHLCReportsRateLimit(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	_, err := c.OHLC(context.Background(), "STOCK", "FPT", "1D", time.Now().Add(-time.Hour), time.Now())
	var ae *APIError
	if !errors.Is(err, market.ErrRateLimited) || !errors.As(err, &ae) || ae.Status != 429 {
		t.Fatalf("%v", err)
	}
}
