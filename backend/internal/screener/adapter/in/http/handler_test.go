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

	"stock-analysis/backend/internal/screener/domain"
)

// stubUC knows one filter, "mine"; names pick the error to return.
type stubUC struct{}

var mine = domain.Filter{ID: "mine", Name: "Blue chips", Criteria: domain.Criteria{Index: "VN30", MinPrice: f(20)}}

func f(v float64) *float64 { return &v }

func (stubUC) List(context.Context, string) ([]domain.Filter, error) {
	return []domain.Filter{mine}, nil
}

func (stubUC) Create(_ context.Context, _, name string, c domain.Criteria) (domain.Filter, error) {
	switch name {
	case "taken":
		return domain.Filter{}, domain.ErrNameTaken
	case "many":
		return domain.Filter{}, domain.ErrTooManyFilters
	case "bad":
		return domain.Filter{}, domain.ErrInvalidCriteria
	case "boom":
		return domain.Filter{}, io.ErrUnexpectedEOF
	}
	return domain.Filter{ID: "new", Name: name, Criteria: c}, nil
}

func (stubUC) Delete(_ context.Context, _, id string) error {
	if id != "mine" {
		return domain.ErrNotFound
	}
	return nil
}

func do(method, path, body string, auth bool) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Routes(r.Group("/api/v1"), Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: stubUC{}, Max: 20,
		Auth: func(c *gin.Context) {
			if c.GetHeader("Authorization") == "" {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
		},
		UserID: func(*gin.Context) string { return "u1" },
	})
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth {
		req.Header.Set("Authorization", "Bearer x")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRoutesNeedAuth(t *testing.T) {
	for _, c := range [][2]string{{"GET", "/api/v1/screener/filters"}, {"POST", "/api/v1/screener/filters"}, {"DELETE", "/api/v1/screener/filters/mine"}} {
		if w := do(c[0], c[1], `{}`, false); w.Code != 401 {
			t.Errorf("%s %s: %d", c[0], c[1], w.Code)
		}
	}
}

func TestList(t *testing.T) {
	w := do("GET", "/api/v1/screener/filters", "", true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"max":20`) ||
		!strings.Contains(w.Body.String(), `"criteria":{"index":"VN30","minPrice":20}`) || !strings.Contains(w.Body.String(), `"createdAt"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestCreate(t *testing.T) {
	ok := `"criteria":{"marketId":"STO"}`
	for _, c := range []struct {
		name, body string
		want       int
		code       string
	}{
		{"created", `{"name":"a",` + ok + `}`, 201, ""},
		{"bad json", `{`, 400, "validation_error"},
		{"unknown field", `{"name":"a",` + ok + `,"admin":true}`, 400, "validation_error"},
		{"unknown criteria field", `{"name":"a","criteria":{"marketId":"STO","sort":"price"}}`, 400, "validation_error"},
		{"wrong type", `{"name":"a","criteria":{"minPrice":"5"}}`, 400, "validation_error"},
		{"too big", `{"name":"` + strings.Repeat("a", 5000) + `",` + ok + `}`, 400, "validation_error"},
		{"invalid criteria", `{"name":"bad",` + ok + `}`, 400, "validation_error"},
		{"name taken", `{"name":"taken",` + ok + `}`, 409, "name_taken"},
		{"too many", `{"name":"many",` + ok + `}`, 422, "too_many_filters"},
		{"internal", `{"name":"boom",` + ok + `}`, 500, "internal_error"},
	} {
		w := do("POST", "/api/v1/screener/filters", c.body, true)
		if w.Code != c.want || (c.code != "" && !strings.Contains(w.Body.String(), `"`+c.code+`"`)) {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body)
		}
	}
}

func TestDelete(t *testing.T) {
	if w := do("DELETE", "/api/v1/screener/filters/mine", "", true); w.Code != 204 {
		t.Fatalf("%d", w.Code)
	}
	if w := do("DELETE", "/api/v1/screener/filters/other", "", true); w.Code != 404 || !strings.Contains(w.Body.String(), `"not_found"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
