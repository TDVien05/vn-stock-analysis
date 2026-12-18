package dnse

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseOHLC(t *testing.T) {
	raw := []byte(`{"t":[1773715500,1773716400],"o":[23.8,23.75],"h":[23.8,23.8],"l":[23.7,23.7],"c":[23.75,23.8],"v":[2530900,514100],"nextTime":0}`)
	got, err := parseOHLC(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Close != 23.8 || got[0].Volume != 2530900 || got[0].Time.Unix() != 1773715500 {
		t.Fatalf("unexpected candles: %+v", got)
	}
	if _, err := parseOHLC([]byte(`{"t":[1],"o":[],"h":[],"l":[],"c":[],"v":[]}`)); err == nil {
		t.Fatal("mismatched arrays must fail")
	}
}

func TestParseMarketIndex(t *testing.T) {
	raw := []byte(`{"marketIndices":[{"marketId":"STO","indexName":"VNINDEX","tradingSessionId":"99",
		"transactionTime":"2026-08-19 15:05:00.108","valueIndexes":2735.41,"totalVolumeTraded":2059678,
		"grossTradeAmount":163.75,"fluctuationUpIssueCount":19,"fluctuationDownIssueCount":7,
		"fluctuationSteadinessIssueCount":11,"fluctuationUpperLimitIssueCount":11,"fluctuationLowerLimitIssueCount":9,
		"highestValueIndexes":2735.41,"lowestValueIndexes":2681.97,"changedValue":12.5,"changedRatio":0.46,"priorValueIndexes":2722.91}]}`)
	s, ok, err := parseMarketIndex(raw)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if s.Name != "VNINDEX" || s.Advancers != 19 || s.Decliners != 7 || s.ChangePercent != 0.46 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
	if s.Time.Format(time.RFC3339) != "2026-08-19T08:05:00Z" {
		t.Fatalf("time not parsed as Vietnam time: %s", s.Time)
	}
	_, ok, err = parseMarketIndex([]byte(`{"marketIndices":[]}`))
	if err != nil || ok {
		t.Fatal("empty list must be ok=false")
	}
}

func TestParseMarketIndexPicksNewestTransactionTime(t *testing.T) {
	raw := []byte(`{"marketIndices":[
		{"indexName":"VNINDEX","transactionTime":"2026-08-19 09:00:00.000","valueIndexes":1},
		{"indexName":"VNINDEX","transactionTime":"2026-08-19 15:05:00.108","valueIndexes":3},
		{"indexName":"VNINDEX","transactionTime":"2026-08-19 11:30:00.000","valueIndexes":2}]}`)
	s, ok, err := parseMarketIndex(raw)
	if err != nil || !ok || s.Value != 3 {
		t.Fatalf("ok=%v err=%v snap=%+v", ok, err, s)
	}
}

func TestLatestIndexWalksBackOverEmptyDays(t *testing.T) {
	var calls atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/price/VNINDEX/market-index" || r.URL.Query().Has("order") {
			t.Errorf("unexpected request %s", r.URL)
		}
		q := r.URL.Query()
		from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
		to, _ := strconv.ParseInt(q.Get("to"), 10, 64)
		if time.Unix(from, 0).In(vnTime).Format("2006-01-02") != time.Unix(to, 0).In(vnTime).Format("2006-01-02") {
			t.Errorf("from and to must be the same VN date: %d %d", from, to)
		}
		if calls.Add(1) < 3 {
			_, _ = io.WriteString(w, `{"marketIndices":[]}`)
			return
		}
		_, _ = io.WriteString(w, `{"marketIndices":[{"indexName":"VNINDEX","valueIndexes":1300.5}]}`)
	})
	s, err := c.LatestIndex(context.Background(), "VNINDEX")
	if err != nil || s.Value != 1300.5 || calls.Load() != 3 {
		t.Fatalf("value=%v err=%v calls=%d", s.Value, err, calls.Load())
	}
}
