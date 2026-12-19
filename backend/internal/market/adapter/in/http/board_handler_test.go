package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeBoard struct {
	page market.BoardPage
	err  error
	got  market.BoardFilter
}

func (f *fakeBoard) Board(_ context.Context, bf market.BoardFilter) (market.BoardPage, error) {
	f.got = bf
	return f.page, f.err
}

func boardGet(f *fakeBoard, query string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/board", NewBoardHandler(f, slog.Default()).Board)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/board"+query, nil))
	return w
}

func TestBoardResponseKeepsUnknownAsNull(t *testing.T) {
	price := 25.5
	f := &fakeBoard{page: market.BoardPage{Total: 2, Page: 1, PageSize: 50, WithData: 1, Listed: 2, Items: []market.BoardRow{
		{Symbol: "HPG", Name: "Hoa Phat", MarketID: "STO", GroupID: "ST", Indices: []string{"VN30"}, Day: "2026-12-17", Price: &price, Live: true},
		{Symbol: "NEW", Indices: []string{}},
	}}}
	w := boardGet(f, "")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var got struct {
		Items    []map[string]any `json:"items"`
		Total    int              `json:"total"`
		Coverage map[string]int   `json:"coverage"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Coverage["withData"] != 1 || got.Coverage["listed"] != 2 {
		t.Fatalf("%s", w.Body)
	}
	hpg, empty := got.Items[0], got.Items[1]
	if hpg["price"] != 25.5 || hpg["live"] != true || hpg["reference"] != nil {
		t.Fatalf("%v", hpg)
	}
	for _, k := range []string{"price", "reference", "ceiling", "floor", "change", "changePct", "volume", "avgValue20"} {
		if v, ok := empty[k]; !ok || v != nil {
			t.Errorf("%s = %v, want null", k, v)
		}
	}
	if empty["live"] != false {
		t.Errorf("live %v", empty["live"])
	}
}

func TestBoardParsesQuery(t *testing.T) {
	f := &fakeBoard{}
	w := boardGet(f, "?q=%20fpt%20&marketId=sto&groupId=st&index=vn30&minPrice=10.5&maxPrice=50&minChange=-3&maxChange=7&minVolume=1000&minValue=1e9&sort=Change&dir=DESC&page=3&pageSize=20")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	g := f.got
	if g.Query != "fpt" || g.MarketID != "STO" || g.GroupID != "ST" || g.Index != "VN30" || g.Sort != "change" || !g.Desc || g.Page != 3 || g.PageSize != 20 ||
		*g.MinPrice != 10.5 || *g.MaxPrice != 50 || *g.MinChange != -3 || *g.MaxChange != 7 || *g.MinVolume != 1000 || *g.MinValue != 1e9 {
		t.Fatalf("%+v", g)
	}
	boardGet(f, "")
	if g := f.got; g.Page != 1 || g.PageSize != 50 || g.Sort != "" || g.Desc || g.MinPrice != nil {
		t.Fatalf("defaults %+v", g)
	}
}

func TestBoardRejectsBadInput(t *testing.T) {
	for _, q := range []string{
		"?marketId=HOSE", "?groupId=X", "?index=vn%2030", "?sort=name", "?dir=up",
		"?minPrice=abc", "?minPrice=NaN", "?maxPrice=Inf", "?minVolume=-Inf", "?minChange=1,5",
		"?minPrice=5&maxPrice=4", "?minChange=2&maxChange=-2",
		"?page=0", "?page=x", "?pageSize=0", "?pageSize=1.5",
	} {
		w := boardGet(&fakeBoard{}, q)
		var e struct{ Error struct{ Code string } }
		if w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error.Code != "validation_error" {
			t.Errorf("%s: %d %s", q, w.Code, w.Body)
		}
	}
}

func TestBoardErrors(t *testing.T) {
	if w := boardGet(&fakeBoard{err: market.ErrNoData}, ""); w.Code != 404 {
		t.Fatalf("no catalog: %d", w.Code)
	}
	if w := boardGet(&fakeBoard{err: context.DeadlineExceeded}, ""); w.Code != 500 {
		t.Fatalf("internal: %d", w.Code)
	}
}
