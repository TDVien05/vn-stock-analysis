package dnse

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

var testFrom = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestParseCorporateKeepsValidEntriesOnly(t *testing.T) {
	long := strings.Repeat("é", 300)
	raw := fmt.Sprintf(`{"corporateActions":[
	 {"symbol":"ACG","name":"  Dividend ","exDate":"2026-10-15","recordDate":"2026-10-16","processDate":"","description":"Payment"},
	 {"symbol":"bad sym","name":"x","exDate":"2026-10-15"},
	 {"symbol":"HPG","name":"x","exDate":"15/10/2026"},
	 {"symbol":"FPT","name":%q,"exDate":"2026-11-01","recordDate":"soon","processDate":"2026-13-45","description":%q}],
	 "pagination":{"pageIndex":1,"pageSize":1000,"totalRecords":4}}`, long, strings.Repeat("d", 1200))
	got, total, n, err := parseCorporate([]byte(raw))
	if err != nil || total != 4 || n != 4 || len(got) != 2 {
		t.Fatalf("%+v total %d n %d err %v", got, total, n, err)
	}
	if got[0].Name != "Dividend" || got[0].RecordDate != "2026-10-16" || got[0].ProcessDate != "" {
		t.Fatalf("%+v", got[0])
	}
	f := got[1]
	if f.RecordDate != "" || f.ProcessDate != "" || len([]rune(f.Name)) != 200 || len(f.Description) != 1000 {
		t.Fatalf("%+v", f)
	}
}

func TestParseCorporateMessageOnlyAnswerIsAnError(t *testing.T) {
	if _, _, _, err := parseCorporate([]byte(`{"message":"upstream error"}`)); err == nil {
		t.Fatal("a 200 without corporateActions must fail, not be an empty list")
	}
	if got, _, _, err := parseCorporate([]byte(`{"corporateActions":[],"pagination":{"totalRecords":0}}`)); err != nil || len(got) != 0 {
		t.Fatalf("an empty list is fine: %v %v", got, err)
	}
}

func TestCorporateActionsPagesUntilTotal(t *testing.T) {
	var pages []string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/market/corporate-actions" || q.Get("page_size") != "1000" || q.Get("time_range") != "30" {
			t.Errorf("unexpected %s", r.URL)
		}
		pages = append(pages, q.Get("page"))
		sym := map[string]string{"1": "AAA", "2": "BBB"}[q.Get("page")]
		_, _ = io.WriteString(w, `{"corporateActions":[{"symbol":"`+sym+`","name":"n","exDate":"2026-12-20"}],"pagination":{"totalRecords":2}}`)
	})
	got, err := c.CorporateActions(context.Background())
	if err != nil || len(got) != 2 || got[1].Symbol != "BBB" || strings.Join(pages, ",") != "1,2" {
		t.Fatalf("%+v pages %v err %v", got, pages, err)
	}
}

func TestCorporateActionsStopsOnEmptyPageAndAtFivePages(t *testing.T) {
	n := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n++
		_, _ = io.WriteString(w, `{"corporateActions":[{"symbol":"AAA","name":"n","exDate":"2026-12-20"}],"pagination":{"totalRecords":99999}}`)
	})
	if _, err := c.CorporateActions(context.Background()); err != nil || n != 5 {
		t.Fatalf("calls %d err %v", n, err)
	}
	n = 0
	c = testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n++
		_, _ = io.WriteString(w, `{"corporateActions":[],"pagination":{"totalRecords":99999}}`)
	})
	if got, err := c.CorporateActions(context.Background()); err != nil || len(got) != 0 || n != 1 {
		t.Fatalf("calls %d err %v", n, err)
	}
}

func TestCorporateActionsFailsOnMessageOnlyPage(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"message":"upstream error"}`) })
	if _, err := c.CorporateActions(context.Background()); err == nil {
		t.Fatal("want error")
	}
}

func TestGetOHLCRefusesLocalResolutions(t *testing.T) {
	c := testClient(t, func(http.ResponseWriter, *http.Request) { t.Error("no request may be sent") })
	for _, r := range []string{"1M", "1Y"} {
		if _, err := c.OHLC(context.Background(), "STOCK", "FPT", r, testFrom, testFrom.Add(24*time.Hour)); err == nil {
			t.Fatalf("%s must not reach DNSE", r)
		}
	}
}
