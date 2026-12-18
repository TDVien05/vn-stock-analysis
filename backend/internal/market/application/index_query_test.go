package application

import (
	"context"
	"errors"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
)

func TestQueryReturnsNoDataBeforeFirstSync(t *testing.T) {
	_, err := NewQuery(newMemCache()).Series(context.Background(), "INDEX", "VNINDEX", "1D")
	if !errors.Is(err, market.ErrNoData) {
		t.Fatalf("want ErrNoData, got %v", err)
	}
}
