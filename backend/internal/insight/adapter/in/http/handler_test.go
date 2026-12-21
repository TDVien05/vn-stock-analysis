package http

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

type fakeAnalyst struct {
	err   error
	got   domain.Request
	asked domain.Question
}

func (f *fakeAnalyst) Snapshot(context.Context, string) (in.Snapshot, error) {
	v := 42.0
	return in.Snapshot{Symbol: "FPT", Technical: &domain.Technical{Bars: 30, LastClose: 54.5, RSI14: &v},
		Data: domain.DataStatus{State: domain.DataClosed, SessionDate: "2026-12-17"}}, f.err
}
func (f *fakeAnalyst) Analyze(_ context.Context, r domain.Request) (in.Analysis, error) {
	f.got = r
	return in.Analysis{Symbol: "FPT", Style: r.Style, Margin: r.Margin, Locale: "vi", Text: "ok", GeneratedAt: time.Unix(1, 0),
		Data: domain.DataStatus{State: domain.DataStale, SessionDate: "2026-12-17"}}, f.err
}

func (f *fakeAnalyst) Ask(_ context.Context, q domain.Question) (in.Answer, error) {
	f.asked = q
	return in.Answer{Symbol: "FPT", Question: q.Text, Text: "answer", GeneratedAt: time.Unix(1, 0),
		Data: domain.DataStatus{State: domain.DataClosed, SessionDate: "2026-12-17"}, Dropped: 2}, f.err
}

func (f *fakeAnalyst) AttachChart(context.Context, string, string, []byte) (domain.SavedReading, error) {
	return domain.SavedReading{}, f.err
}
func (f *fakeAnalyst) SavedChart(context.Context, string, string) ([]byte, string, error) {
	return nil, "", f.err
}
func (f *fakeAnalyst) Saved(context.Context, string, string) ([]domain.SavedReading, error) {
	return nil, f.err
}
func (f *fakeAnalyst) SavedOne(context.Context, string, string) (domain.SavedReading, error) {
	return domain.SavedReading{}, f.err
}
func (f *fakeAnalyst) DeleteSaved(context.Context, string, string) error { return f.err }

type allowAll struct{}

func (allowAll) Allow(context.Context, string, int, time.Duration) (bool, error) { return true, nil }

func router(signedIn bool, a *fakeAnalyst) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{
		Log: log, Analyst: a, RateLimiter: allowAll{}, RateMax: 10, RateWin: time.Minute,
		UserID: func(*gin.Context) string { return "u1" },
		Auth: func(c *gin.Context) {
			if !signedIn {
				httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "no token")
			}
		},
	})
	return r
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSnapshotIsPublicAndCarriesTheIndicators(t *testing.T) {
	w := do(router(false, &fakeAnalyst{}), "GET", "/api/v1/insight/FPT", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"rsi14":42`) || !strings.Contains(w.Body.String(), `"sma200":null`) ||
		!strings.Contains(w.Body.String(), `"data":{"state":"closed","sessionDate":"2026-12-17"}`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAnalyzeNeedsSignInAndAFixedStyle(t *testing.T) {
	a := &fakeAnalyst{}
	if w := do(router(false, a), "POST", "/api/v1/insight/FPT/analysis", `{"style":"swing"}`); w.Code != 401 {
		t.Fatalf("anonymous: %d", w.Code)
	}
	if w := do(router(true, a), "POST", "/api/v1/insight/FPT/analysis", `{"style":"buy the dip"}`); w.Code != 422 {
		t.Fatalf("free-text style: %d", w.Code)
	}
	if w := do(router(true, a), "POST", "/api/v1/insight/FPT/analysis", `not json`); w.Code != 400 {
		t.Fatalf("bad body: %d", w.Code)
	}
	w := do(router(true, a), "POST", "/api/v1/insight/FPT/analysis", `{"style":"long_term","margin":true,"locale":"en"}`)
	if w.Code != 200 || a.got.Style != domain.StyleLongTerm || !a.got.Margin || a.got.Locale != "en" || a.got.Symbol != "FPT" {
		t.Fatalf("%d %+v", w.Code, a.got)
	}
	if !strings.Contains(w.Body.String(), `"style":"long_term"`) || !strings.Contains(w.Body.String(), `"margin":true`) ||
		!strings.Contains(w.Body.String(), `"data":{"state":"stale"`) {
		t.Fatalf("%s", w.Body)
	}
}

func TestErrorsMapToStatusCodes(t *testing.T) {
	for err, want := range map[error]int{
		domain.ErrInvalidSymbol:    422,
		domain.ErrNoData:           404,
		domain.ErrLLMNotConfigured: 503,
		domain.ErrLLMFailed:        502,
		domain.ErrAdvice:           502,
		errors.New("boom"):         500,
	} {
		w := do(router(true, &fakeAnalyst{err: err}), "POST", "/api/v1/insight/FPT/analysis", `{"style":"swing"}`)
		if w.Code != want {
			t.Errorf("%v: %d, want %d", err, w.Code, want)
		}
	}
	if w := do(router(true, &fakeAnalyst{err: domain.ErrAdvice}), "POST", "/api/v1/insight/FPT/analysis", `{"style":"swing"}`); w.Code != 502 || !strings.Contains(w.Body.String(), `"advice_blocked"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do(router(true, &fakeAnalyst{err: domain.ErrNoData}), "GET", "/api/v1/insight/FPT", ""); w.Code != 404 || !strings.Contains(w.Body.String(), `"no_data"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAskNeedsSignInAndMapsItsErrors(t *testing.T) {
	a := &fakeAnalyst{}
	const path = "/api/v1/insight/FPT/ask"
	if w := do(router(false, a), "POST", path, `{"question":"RSI là gì?"}`); w.Code != 401 {
		t.Fatalf("anonymous: %d", w.Code)
	}
	if w := do(router(true, a), "POST", path, `not json`); w.Code != 400 {
		t.Fatalf("bad body: %d", w.Code)
	}
	w := do(router(true, a), "POST", path, `{"question":"RSI là gì?","locale":"en"}`)
	if w.Code != 200 || a.asked.Symbol != "FPT" || a.asked.Text != "RSI là gì?" || a.asked.Locale != "en" {
		t.Fatalf("%d %+v", w.Code, a.asked)
	}
	for _, want := range []string{`"answer":"answer"`, `"question":"RSI là gì?"`, `"droppedParts":2`, `"data":{"state":"closed"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("body lacks %s: %s", want, w.Body)
		}
	}
	for err, want := range map[error]int{domain.ErrInvalidQuestion: 422, domain.ErrUnverified: 502, domain.ErrAdvice: 502, domain.ErrNoData: 404} {
		if w := do(router(true, &fakeAnalyst{err: err}), "POST", path, `{"question":"x"}`); w.Code != want {
			t.Errorf("%v: %d, want %d", err, w.Code, want)
		}
	}
	if w := do(router(true, &fakeAnalyst{err: domain.ErrUnverified}), "POST", path, `{"question":"x"}`); !strings.Contains(w.Body.String(), `"answer_unverified"`) {
		t.Fatal(w.Body)
	}
	if w := do(router(true, a), "POST", "/api/v1/insight/FPT/analysis", `{"style":"swing"}`); !strings.Contains(w.Body.String(), `"droppedParts":0`) {
		t.Fatalf("every reading says how much was dropped: %s", w.Body)
	}
}

func TestSavedRouteDoesNotShadowTickers(t *testing.T) {
	r := router(false, &fakeAnalyst{})
	if w := do(r, "GET", "/api/v1/insight/SAVED", ""); w.Code != http.StatusOK { // a ticker is upper case: the snapshot
		t.Errorf("SAVED: %d", w.Code)
	}
	if w := do(r, "GET", "/api/v1/insight/saved", ""); w.Code != http.StatusUnauthorized { // the private list
		t.Errorf("saved: %d", w.Code)
	}
}

func TestChartUploadIsLimitedAndTheBodyNeedsNoJSONLimit(t *testing.T) {
	r := router(true, &fakeAnalyst{})
	w := do(r, "PUT", "/api/v1/insight/saved/abc/chart", strings.Repeat("x", domain.MaxChartBytes+1))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("over the limit: %d", w.Code)
	}
	// Over the 64 KiB JSON limit but under the picture limit: it reaches the use case.
	w = do(r, "PUT", "/api/v1/insight/saved/abc/chart", strings.Repeat("x", 200<<10))
	if w.Code != http.StatusOK {
		t.Errorf("a picture-sized body: %d", w.Code)
	}
	if w := do(router(false, &fakeAnalyst{}), "PUT", "/api/v1/insight/saved/abc/chart", "x"); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
}
