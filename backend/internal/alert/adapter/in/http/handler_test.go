package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequiresAuth(t *testing.T) {
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/v1/alerts"}, {"POST", "/api/v1/alerts"}, {"PATCH", "/api/v1/alerts/x"},
		{"DELETE", "/api/v1/alerts/x"}, {"GET", "/api/v1/notifications"}, {"POST", "/api/v1/notifications/read"},
	} {
		w := httptest.NewRecorder()
		engine().ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
}

func TestNotMyAlertIs404(t *testing.T) {
	for _, c := range []struct{ method, path, body string }{
		{"PATCH", "/api/v1/alerts/theirs", `{"active":true}`},
		{"DELETE", "/api/v1/alerts/theirs", ""},
	} {
		if w := do(c.method, c.path, c.body); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"not_found"`) {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
}

func TestListShape(t *testing.T) {
	w := do("GET", "/api/v1/alerts", "")
	var got struct {
		Alerts       []map[string]any `json:"alerts"`
		EmailEnabled bool             `json:"emailEnabled"`
		Max          int              `json:"max"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got.Alerts) != 1 || !got.EmailEnabled || got.Max != 50 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if v, ok := got.Alerts[0]["lastTriggeredAt"]; !ok || v != nil {
		t.Fatalf("lastTriggeredAt must be null: %v", got.Alerts[0])
	}
}

func TestCreateErrors(t *testing.T) {
	for _, c := range []struct {
		symbol string
		status int
		code   string
	}{
		{"FPT", 201, ""}, {"ZZZ", 422, CodeUnknownSymbol}, {"DUP", 409, CodeDuplicate}, {"MET", 422, CodeAlreadyMet},
		{"MANY", 422, CodeTooManyAlerts}, {"CAT", 503, CodeCatalogUnavailable}, {"BAD", 400, "validation_error"},
	} {
		w := do("POST", "/api/v1/alerts", `{"symbol":"`+c.symbol+`","kind":"price_above","threshold":1}`)
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) {
			t.Errorf("%s: %d %s", c.symbol, w.Code, w.Body)
		}
	}
	if w := do("POST", "/api/v1/alerts", `not json`); w.Code != http.StatusBadRequest {
		t.Fatalf("%d", w.Code)
	}
	if w := do("POST", "/api/v1/alerts", `{"symbol":"FPT","threshold":"x"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("%d", w.Code)
	}
}

func TestUpdateDeleteAndNotifications(t *testing.T) {
	if w := do("PATCH", "/api/v1/alerts/mine", `{"threshold":120}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do("DELETE", "/api/v1/alerts/mine", ""); w.Code != http.StatusNoContent {
		t.Fatalf("%d", w.Code)
	}
	w := do("GET", "/api/v1/notifications", "")
	var got struct {
		Notifications []struct {
			ID   string `json:"id"`
			Read bool   `json:"read"`
		} `json:"notifications"`
		Unread int `json:"unread"`
	}
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got.Notifications) != 2 || got.Notifications[0].Read || !got.Notifications[1].Read || got.Unread != 1 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do("POST", "/api/v1/notifications/read", `{"upTo":"2026-12-17T10:00:00.123456789Z"}`); w.Code != http.StatusNoContent {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for _, body := range []string{`{}`, `{"upTo":"yesterday"}`} {
		if w := do("POST", "/api/v1/notifications/read", body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", body, w.Code)
		}
	}
}
