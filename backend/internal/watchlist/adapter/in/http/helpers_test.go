package http

import (
	"context"
	"github.com/gin-gonic/gin"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"stock-analysis/backend/internal/watchlist/domain"
	"strings"
)

// stubUC returns ErrNotFound for any list that is not "mine".
type stubUC struct{}

func (stubUC) List(context.Context, string) ([]domain.Watchlist, error) { return nil, nil }

func (stubUC) Create(_ context.Context, _, name string) (domain.Watchlist, error) {
	return domain.Watchlist{ID: "mine", Name: name}, nil
}

func (stubUC) Rename(_ context.Context, _, id, _ string) (domain.Watchlist, error) { return get(id) }

func (stubUC) Delete(_ context.Context, _, id string) error {
	_, err := get(id)
	return err
}

func (stubUC) AddSymbol(_ context.Context, _, id, s string) (domain.Watchlist, error) {
	if s == "ZZZ" {
		return domain.Watchlist{}, domain.ErrUnknownSymbol
	}
	return get(id)
}

func (stubUC) RemoveSymbol(_ context.Context, _, id, _ string) (domain.Watchlist, error) {
	return get(id)
}

func get(id string) (domain.Watchlist, error) {
	if id != "mine" {
		return domain.Watchlist{}, domain.ErrNotFound
	}
	return domain.Watchlist{ID: id, Name: "Main", Items: []domain.Item{{Symbol: "FPT"}}}, nil
}

func engine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
	}
	Routes(r.Group("/api/v1"), Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: stubUC{}, Auth: auth,
		UserID: func(*gin.Context) string { return "u1" },
	})
	return r
}

func do(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer x")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine().ServeHTTP(w, req)
	return w
}
