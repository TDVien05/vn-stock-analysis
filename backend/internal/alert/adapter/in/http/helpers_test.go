package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/alert/domain"
)

// stubUC knows one alert, "mine"; anything else is someone else's.
type stubUC struct{}

var mine = domain.Alert{ID: "mine", Symbol: "FPT", Kind: domain.PriceAbove, Threshold: 110, Active: true, CreatedAt: time.Unix(1, 0)}

func (stubUC) List(context.Context, string) ([]domain.Alert, error) { return []domain.Alert{mine}, nil }

func (stubUC) Create(_ context.Context, _, symbol string, kind domain.Kind, _ float64, _ bool, _ string) (domain.Alert, error) {
	switch symbol {
	case "ZZZ":
		return domain.Alert{}, domain.ErrUnknownSymbol
	case "DUP":
		return domain.Alert{}, domain.ErrDuplicate
	case "MET":
		return domain.Alert{}, domain.ErrAlreadyMet
	case "MANY":
		return domain.Alert{}, domain.ErrTooManyAlerts
	case "CAT":
		return domain.Alert{}, domain.ErrCatalogUnavailable
	case "BAD":
		return domain.Alert{}, domain.ErrInvalidKind
	}
	return domain.Alert{ID: "new", Symbol: symbol, Kind: kind}, nil
}

func (stubUC) Update(_ context.Context, _, id string, _ domain.Patch) (domain.Alert, error) {
	if id != "mine" {
		return domain.Alert{}, domain.ErrNotFound
	}
	return mine, nil
}

func (stubUC) Delete(_ context.Context, _, id string) error {
	if id != "mine" {
		return domain.ErrNotFound
	}
	return nil
}

func (stubUC) Notifications(context.Context, string) ([]domain.Notification, int, error) {
	read := time.Unix(2, 0)
	return []domain.Notification{{ID: "n1", Kind: domain.News, Symbol: "FPT", Title: "t", URL: "u"}, {ID: "n2", ReadAt: &read}}, 1, nil
}

func (stubUC) MarkRead(context.Context, string, time.Time) error { return nil }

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
		UserID: func(*gin.Context) string { return "u1" }, EmailEnabled: true, Max: 50,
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
