package application

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/out"
)

func TestAnalyzeUsesPricesAndTheStyleCriteria(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	a, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil {
		t.Fatal(err)
	}
	if a.Symbol != "FPT" || a.Text == "" || a.Technical == nil || a.Model != "test/chat" {
		t.Fatalf("%+v", a)
	}
	u := r.chat.users[0]
	for _, want := range []string{`"rsi14"`, "swing trading", "RSI14 level", "thousand VND"} {
		if !strings.Contains(u, want) {
			t.Errorf("facts lack %q", want)
		}
	}
	if strings.Contains(u, "Price change over 120 and 250 bars") {
		t.Error("only the chosen style's criteria are sent")
	}
	for _, want := range []string{"Never tell the reader to buy, sell", "Never give a price target", "Vietnamese", "Nguyên tắc quản trị rủi ro chung"} {
		if !strings.Contains(r.chat.system, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
	if !strings.Contains(r.chat.system, "Do not write a disclaimer") {
		t.Error("the model is told the app shows the disclaimer")
	}
	if strings.Contains(r.chat.system, "%!") {
		t.Fatal("the system prompt has a formatting error")
	}
	if strings.Contains(r.chat.system, "Lưu ý khi dùng ký quỹ") {
		t.Error("no margin section when the reader does not use margin")
	}
}

func TestMarginAddsItsSectionAndEnglishSwitchesTheLanguage(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	rq := req(domain.StyleLongTerm, true)
	rq.Locale = "en"
	got, err := r.svc.Analyze(context.Background(), rq)
	if err != nil {
		t.Fatal(err)
	}
	// The client splits the text on the same headings the model was told to write.
	if len(got.Sections) != 7 || got.Sections[5] != "Using margin" || !strings.Contains(r.chat.system, got.Sections[6]) {
		t.Fatalf("sections: %v", got.Sections)
	}
	if !strings.Contains(r.chat.system, "Using margin") || !strings.Contains(r.chat.system, "English") ||
		!strings.Contains(r.chat.system, "Do not suggest a margin ratio") {
		t.Fatal(r.chat.system)
	}
	if !strings.Contains(r.chat.users[0], `"usesMargin": true`) {
		t.Fatal("the facts carry the margin flag")
	}
}

func TestNoPriceHistoryIsNotFound(t *testing.T) {
	r := newRig(fakeCandles{})
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); !errors.Is(err, domain.ErrNoData) {
		t.Fatalf("nothing at all: %v", err)
	}
	if r.chat.calls != 0 {
		t.Fatal("no model call without data")
	}
	if _, err := r.svc.Snapshot(context.Background(), "FPT"); !errors.Is(err, domain.ErrNoData) {
		t.Fatalf("snapshot without data: %v", err)
	}
}

func TestInvalidInputIsRefusedBeforeAnyCall(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	if _, err := r.svc.Analyze(context.Background(), domain.Request{Symbol: "FPT", Style: "yolo"}); !errors.Is(err, domain.ErrInvalidStyle) {
		t.Fatalf("free-text style: %v", err)
	}
	if _, err := r.svc.Analyze(context.Background(), domain.Request{Symbol: "FPT; drop", Style: domain.StyleSwing}); !errors.Is(err, domain.ErrInvalidSymbol) {
		t.Fatalf("bad symbol: %v", err)
	}
	if r.chat.calls != 0 {
		t.Fatal("no call")
	}
}

func TestAdviceIsRetriedOnceThenRefused(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)},
		"Nhà đầu tư nên mua FPT.", "Tổng quan\nDữ liệu cho thấy doanh thu tăng.")
	a, err := r.svc.Analyze(context.Background(), req(domain.StyleLongTerm, false))
	if err != nil || r.chat.calls != 2 || strings.Contains(a.Text, "nên mua") {
		t.Fatalf("a clean second answer is used: %+v %v", a, err)
	}
	if !strings.Contains(r.chat.users[1], "previous answer gave buy/sell advice") {
		t.Fatal("the retry carries the reminder")
	}

	r = newRig(fakeCandles{list: candles(80)}, "Giá mục tiêu 120.")
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleLongTerm, false)); !errors.Is(err, domain.ErrAdvice) {
		t.Fatalf("advice twice is refused: %v", err)
	}
	if len(r.cache.kv) != 0 {
		t.Fatal("a refused answer is never cached")
	}
}

func TestReadingsAreCachedPerStyleMarginAndLanguage(t *testing.T) {
	r := newRig(fakeCandles{list: candles(40)})
	ctx := context.Background()
	first, _ := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	again, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 1 || again.Text != first.Text || again.Technical == nil {
		t.Fatalf("the same request is served from cache with its numbers: %d %v", r.chat.calls, err)
	}
	_, _ = r.svc.Analyze(ctx, req(domain.StyleSwing, true))
	_, _ = r.svc.Analyze(ctx, req(domain.StyleLongTerm, false))
	en := req(domain.StyleSwing, false)
	en.Locale = "en"
	_, _ = r.svc.Analyze(ctx, en)
	if r.chat.calls != 4 {
		t.Fatalf("margin, style and language each get their own reading: %d", r.chat.calls)
	}
}

func TestModelErrorsAreClassified(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	r.chat.configured = false
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); !errors.Is(err, domain.ErrLLMNotConfigured) {
		t.Fatalf("%v", err)
	}
	r.chat.configured, r.chat.err = true, errors.New("status 500")
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); !errors.Is(err, domain.ErrLLMFailed) {
		t.Fatalf("%v", err)
	}
}

func TestSnapshotNeedsNoModel(t *testing.T) {
	r := newRig(fakeCandles{list: candles(30)})
	r.chat.configured = false
	s, err := r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || s.Symbol != "FPT" || s.Technical == nil || s.Technical.Bars != 30 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestDataStatusReachesFactsAndSnapshot(t *testing.T) {
	vn := time.FixedZone("ICT", 7*3600)
	last := candles(80)[79].Time // 2026-03-21
	r := newRig(fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 16, 0, 0, 0, vn)})
	r.svc.Clock = fakeClock{clock: domain.MarketClock{
		Now: time.Date(2026, 3, 22, 10, 0, 0, 0, vn), CalendarKnown: true, PhaseKnown: true,
		LastSession: last, LastSessionFetched: time.Date(2026, 3, 22, 9, 0, 0, 0, vn),
	}}
	snap, err := r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || snap.Data.State != domain.DataClosed || snap.Data.SessionDate != "2026-03-21" {
		t.Fatalf("snapshot data = %+v, %v", snap.Data, err)
	}
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.chat.users[0], `"lastBar": "closed"`) {
		t.Errorf("facts lack the data status:\n%s", r.chat.users[0])
	}
}

func TestDataStateIsPartOfTheCacheKey(t *testing.T) {
	vn := time.FixedZone("ICT", 7*3600)
	last := candles(80)[79].Time // 2026-03-21
	r := newRig(fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 15, 10, 0, 0, vn)})
	ctx := context.Background()
	clock := func(now time.Time, trading bool) fakeClock {
		return fakeClock{clock: domain.MarketClock{
			Now: now, CalendarKnown: true, PhaseKnown: true, Started: true, Trading: trading,
			LastSession: last, LastSessionFetched: now.Add(-10 * time.Minute),
		}}
	}

	r.svc.Clock = clock(time.Date(2026, 3, 21, 15, 20, 0, 0, vn), true)
	first, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil || first.Data.State != domain.DataInProgress || r.chat.calls != 1 {
		t.Fatalf("trading: %+v %v calls=%d", first.Data, err, r.chat.calls)
	}

	// Same candles and fetch time; only the calendar moves past the close.
	r.svc.Clock = clock(time.Date(2026, 3, 21, 16, 0, 0, 0, vn), false)
	second, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil || second.Data.State != domain.DataClosed || r.chat.calls != 2 {
		t.Fatalf("closed must not reuse the in-progress reading: %+v %v calls=%d", second.Data, err, r.chat.calls)
	}
}

func TestWithoutACalendarTheStateIsUnknownNotAnError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		clock out.MarketClock
	}{
		{"no clock wired", nil},
		{"clock fails", fakeClock{err: errors.New("calendar down")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(fakeCandles{list: candles(80), fetched: time.Unix(1000, 0)})
			r.svc.Clock = tc.clock
			got, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
			if err != nil || got.Data.State != domain.DataUnknown || got.Data.SessionDate != "" {
				t.Fatalf("%+v %v", got.Data, err)
			}
			if !strings.Contains(r.chat.users[0], `"lastBar": "unknown"`) {
				t.Error("facts say the state is unknown")
			}
		})
	}
}

func TestFactsListIndicatorsThatNeedMoreBars(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil {
		t.Fatal(err)
	}
	// The facts are a JSON document after the one-line header.
	body := r.chat.users[0][strings.Index(r.chat.users[0], "\n")+1:]
	var doc struct {
		DataStatus struct {
			Missing []string `json:"missingIndicators"`
		} `json:"dataStatus"`
	}
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"sma200", "change250BarsPct"} {
		if !slices.Contains(doc.DataStatus.Missing, want) {
			t.Errorf("missingIndicators %v lacks %q", doc.DataStatus.Missing, want)
		}
	}
}

const badRisk = "Tổng quan\nGiá đóng cửa 59.\nRủi ro\n- Doanh thu tăng 25%."

func TestUnsupportedNumbersAreRetriedThenDroppedAndCounted(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)}, badRisk)
	a, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 2 {
		t.Fatalf("%v calls=%d", err, r.chat.calls)
	}
	if !strings.Contains(r.chat.users[1], "not in the facts") || !strings.Contains(r.chat.users[1], ": 25.") {
		t.Fatalf("the retry names the number: %q", r.chat.users[1])
	}
	if a.Dropped != 1 || strings.Contains(a.Text, "25%") || !strings.Contains(a.Text, "Rủi ro\nPhần này đã được bỏ vì số liệu không khớp với dữ liệu.") || !strings.Contains(a.Text, "Giá đóng cửa 59.") {
		t.Fatalf("%d %q", a.Dropped, a.Text)
	}
	again, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 2 || again.Dropped != 1 || again.Text != a.Text {
		t.Fatalf("the cache keeps the count: %+v %v", again, err)
	}
	if b, _ := json.Marshal(cached{Dropped: 1}); !strings.Contains(string(b), `"dropped":1`) {
		t.Fatal(string(b))
	}
}

func TestFirstAnswerCleanedIsTheFallback(t *testing.T) {
	// The second answer is advice: the first one, cleaned, is shown.
	r := newRig(fakeCandles{list: candles(80)}, badRisk, "Nhà đầu tư nên mua FPT.")
	a, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 2 || a.Dropped != 1 || strings.Contains(a.Text, "25%") || !strings.Contains(a.Text, "Giá đóng cửa 59.") {
		t.Fatalf("%+v %v", a, err)
	}
	// The second call fails.
	r = newRig(fakeCandles{list: candles(80)}, badRisk)
	r.chat.failFrom = 2
	a, err = r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || a.Dropped != 1 || strings.Contains(a.Text, "25%") {
		t.Fatalf("%+v %v", a, err)
	}
	// Advice in the first answer is not rescued by a failing second call.
	r = newRig(fakeCandles{list: candles(80)}, "Nhà đầu tư nên mua FPT.")
	r.chat.failFrom = 2
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); !errors.Is(err, domain.ErrLLMFailed) {
		t.Fatalf("%v", err)
	}
}

func TestIndexComparisonIsOptional(t *testing.T) {
	idx := candles(80)
	for i := range idx {
		idx[i].Close = 1000
	}
	r := newRig(fakeCandles{list: candles(80), index: idx})
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil || !strings.Contains(r.chat.users[0], `"vsIndex20BarsPts": 0`) {
		t.Fatalf("%v\n%s", err, r.chat.users[0])
	}
	r = newRig(fakeCandles{list: candles(80), indexErr: errors.New("redis down")})
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil {
		t.Fatalf("an index error only drops the comparison: %v", err)
	}
	if strings.Contains(r.chat.users[0], `"vsIndex20BarsPts": `) {
		t.Fatal("no index, no comparison")
	}
}

func TestFactsSayWhichExtremeIsNearer(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)})
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil {
		t.Fatal(err)
	}
	// Close 59 against a 20-bar range of 48 to 60: the high is nearer.
	if !strings.Contains(r.chat.users[0], `"closerTo20Bar": "high"`) || !strings.Contains(r.chat.users[0], `"closerTo60Bar": "high"`) {
		t.Fatalf("%s", r.chat.users[0])
	}
}
