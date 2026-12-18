package dnse

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	market "stock-analysis/backend/internal/market/domain"
)

func TestParseWorkingDates(t *testing.T) {
	got, err := parseWorkingDates([]byte(`{"workingDates":["2026-04-16","2026-04-17","not-a-date","2026-04-20"]}`))
	if err != nil || len(got) != 3 || got[0] != "2026-04-16" || got[2] != "2026-04-20" {
		t.Fatalf("got %v err %v", got, err)
	}
	if _, err := parseWorkingDates([]byte(`[`)); err == nil {
		t.Fatal("bad json must fail")
	}
}

const sessionSample = `{"tradingSessions":[
 {"marketId":"DVX","boardId":"G1","tscProdGrpId":"FBX","tradingSessionId":"99","eventId":"AD2","time":"2026-12-11 14:45:00.076"},
 {"marketId":"STO","boardId":"G1","tscProdGrpId":"STO","tradingSessionId":"99","eventId":"AC2","time":"2026-12-11 14:45:00.078"}]}`

func TestParseTradingSessionPicksBoardAndGroup(t *testing.T) {
	s, err := parseTradingSession([]byte(sessionSample), "G1", "STO")
	if err != nil || s.MarketID != "STO" || s.EventID != "AC2" || s.SessionID != "99" {
		t.Fatalf("got %+v err %v", s, err)
	}
	if s.Time.In(market.VNZone).Format("2006-01-02 15:04") != "2026-12-11 14:45" {
		t.Fatalf("time parsed as %s", s.Time)
	}
	if _, err := parseTradingSession([]byte(sessionSample), "G4", "STO"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("missing board must be ErrNoData, got %v", err)
	}
}

func TestCalendarCallsSendFiltersAndNeedNoParamsForDates(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/market/working-dates":
			if r.URL.RawQuery != "" {
				t.Errorf("working-dates takes no query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"workingDates":["2026-12-14"]}`)
		case "/market/trading-session":
			if r.URL.Query().Get("boardId") != "G1" || r.URL.Query().Get("tscProdGrpId") != "STO" {
				t.Errorf("filters missing: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, sessionSample)
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	})
	d, err := c.WorkingDates(context.Background())
	if err != nil || len(d) != 1 {
		t.Fatalf("dates %v err %v", d, err)
	}
	if s, err := c.TradingSession(context.Background(), "G1", "STO"); err != nil || s.EventID != "AC2" {
		t.Fatalf("session %+v err %v", s, err)
	}
}
