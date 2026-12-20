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

// withLastClose is candles(80) with the last close scaled: same last date, different numbers.
func withLastClose(f float64) []domain.Candle {
	c := candles(80)
	c[79].Close *= f
	c[79].High = max(c[79].High, c[79].Close)
	return c
}

func TestCachedReadingIsReusedUntilTheNumbersMove(t *testing.T) {
	ctx := context.Background()
	r := newRig(fakeCandles{list: candles(80)}, "Tổng quan\nDữ liệu cho thấy xu hướng.")
	first, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil {
		t.Fatal(err)
	}
	// +1% of the close: no significant move, the reading and its own numbers are served again.
	r.svc.Candles = fakeCandles{list: withLastClose(1.01)}
	again, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 1 || again.Technical.LastClose != first.Technical.LastClose || !again.GeneratedAt.Equal(first.GeneratedAt) {
		t.Fatalf("calls=%d %v", r.chat.calls, err)
	}
	if len(again.Criteria) != 4 || again.Criteria[0].Code != "trend_short" {
		t.Fatalf("criteria of the swing style: %+v", again.Criteria)
	}
	// +5%: more than 2% from the numbers of the reading, so it is written again.
	r.svc.Candles = fakeCandles{list: withLastClose(1.05)}
	moved, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 2 || moved.Technical.LastClose <= first.Technical.LastClose {
		t.Fatalf("calls=%d %v", r.chat.calls, err)
	}
	// A new last bar is never served from the old reading, however close the numbers are.
	r.svc.Candles = fakeCandles{list: candles(81)}
	if _, err := r.svc.Analyze(ctx, req(domain.StyleSwing, false)); err != nil || r.chat.calls != 3 {
		t.Fatalf("calls=%d %v", r.chat.calls, err)
	}
}

func TestCachedReadingKeepsTheDataStatusItWasWrittenFor(t *testing.T) {
	vn := time.FixedZone("ICT", 7*3600)
	last := candles(80)[79].Time
	r := newRig(fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 10, 50, 0, 0, vn)}, "Tổng quan\nDữ liệu cho thấy xu hướng.")
	r.svc.Clock = fakeClock{clock: domain.MarketClock{
		Now: time.Date(2026, 3, 21, 11, 0, 0, 0, vn), CalendarKnown: true, PhaseKnown: true, Started: true, Trading: true,
		LastSession: last, LastSessionFetched: time.Date(2026, 3, 21, 10, 59, 0, 0, vn),
	}}
	first, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || first.Data.State != domain.DataInProgress {
		t.Fatalf("%+v %v", first.Data, err)
	}
	// Five minutes later it is still in progress, so the cache serves it, with the state as of the reading.
	r.svc.Clock = fakeClock{clock: domain.MarketClock{
		Now: time.Date(2026, 3, 21, 11, 5, 0, 0, vn), CalendarKnown: true, PhaseKnown: true, Started: true, Trading: true,
		LastSession: last, LastSessionFetched: time.Date(2026, 3, 21, 11, 4, 0, 0, vn),
	}}
	r.svc.Candles = fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 11, 2, 0, 0, vn)}
	again, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	if err != nil || r.chat.calls != 1 || again.Data != first.Data {
		t.Fatalf("calls=%d %+v %v", r.chat.calls, again.Data, err)
	}
}

func TestIndexComparisonComingBackRegeneratesTheReading(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80), indexErr: errors.New("redis down")})
	_, _ = r.svc.Analyze(context.Background(), req(domain.StyleSwing, false))
	idx := candles(80)
	r.svc.Candles = fakeCandles{list: candles(80), index: idx}
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil || r.chat.calls != 2 {
		t.Fatalf("calls=%d %v", r.chat.calls, err)
	}
}

func TestCriteriaGradesAreInTheFactsAndTheSnapshot(t *testing.T) {
	r := newRig(fakeCandles{list: candles(260)})
	snap, err := r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || len(snap.Criteria) != 3 || len(snap.Criteria[domain.StyleLongTerm]) != 4 || len(snap.Criteria[domain.StyleCyclical]) != 3 {
		t.Fatalf("%+v %v", snap.Criteria, err)
	}
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleLongTerm, false)); err != nil {
		t.Fatal(err)
	}
	u := r.chat.users[0]
	for _, want := range []string{`"criteriaGrades"`, `"criterion": "long-term trend"`, `"grade":`, "the close is above SMA200", "ATR14 as a percent of the price is below 2.5", `"volumeRatioBasis"`} {
		if !strings.Contains(u, want) {
			t.Errorf("facts lack %q", want)
		}
	}
	if !strings.Contains(r.chat.system, "never change, re-grade or contradict a grade") && !strings.Contains(strings.ToLower(r.chat.system), "never change, re-grade or contradict a grade") {
		t.Error("the prompt forbids re-grading")
	}
	if !strings.Contains(PromptVersion, "v10") {
		t.Error(PromptVersion)
	}
}

// intradayBars is 12 earlier sessions of 24 bars (100 shares each) up to 20 March and today's first slots.
func intradayBars(todaySlots int, todayVolume int64) []domain.Candle {
	vn := time.FixedZone("ICT", 7*3600)
	var out []domain.Candle
	add := func(day, slots int, v int64) {
		for s := 0; s < slots; s++ {
			out = append(out, domain.Candle{Time: time.Date(2026, 3, day, 9, 0, 0, 0, vn).Add(time.Duration(s) * 15 * time.Minute), Volume: v})
		}
	}
	for d := 8; d <= 20; d++ {
		add(d, 24, 100)
	}
	add(21, todaySlots, todayVolume)
	return out
}

func TestPartialBarGetsTheSameTimeVolumeRatio(t *testing.T) {
	vn := time.FixedZone("ICT", 7*3600)
	last := candles(80)[79].Time
	clock := fakeClock{clock: domain.MarketClock{
		Now: time.Date(2026, 3, 21, 11, 10, 0, 0, vn), CalendarKnown: true, PhaseKnown: true, Started: true, Trading: true,
		LastSession: last, LastSessionFetched: time.Date(2026, 3, 21, 11, 9, 0, 0, vn),
	}}
	daily := fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 11, 5, 0, 0, vn)}
	daily.intraday = domain.History{Candles: intradayBars(8, 250), FetchedAt: time.Date(2026, 3, 21, 11, 5, 0, 0, vn)}
	r := newRig(daily)
	r.svc.Clock = clock
	snap, err := r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || snap.Data.State != domain.DataInProgress {
		t.Fatalf("%+v %v", snap.Data, err)
	}
	tc := snap.Technical
	if tc.VolumeBasis != domain.VolumeSameTime || tc.VolumeAsOf != "11:00" || tc.VolumeRatio20 == nil || *tc.VolumeRatio20 != 2.5 {
		t.Fatalf("%s %s %v", tc.VolumeBasis, tc.VolumeAsOf, tc.VolumeRatio20)
	}

	// The intraday cache cannot be read: a warning and no ratio, never the full-day one.
	daily.intradayErr = errors.New("redis down")
	r.svc.Candles = daily
	snap, err = r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || snap.Technical.VolumeRatio20 != nil || snap.Technical.VolumeBasis != domain.VolumeSameTime {
		t.Fatalf("%+v %v", snap.Technical, err)
	}
	if _, err := r.svc.Analyze(context.Background(), req(domain.StyleSwing, false)); err != nil || !strings.Contains(r.chat.users[0], "no volume ratio") {
		t.Fatalf("the model is told there is no ratio: %v", err)
	}
}

func TestClosedBarKeepsTheFullDayVolumeRatio(t *testing.T) {
	vn := time.FixedZone("ICT", 7*3600)
	last := candles(80)[79].Time
	daily := fakeCandles{list: candles(80), fetched: time.Date(2026, 3, 21, 16, 0, 0, 0, vn)}
	daily.intradayErr = errors.New("must not be read for a final bar")
	r := newRig(daily)
	r.svc.Clock = fakeClock{clock: domain.MarketClock{
		Now: time.Date(2026, 3, 22, 10, 0, 0, 0, vn), CalendarKnown: true, PhaseKnown: true,
		LastSession: last, LastSessionFetched: time.Date(2026, 3, 22, 9, 0, 0, 0, vn),
	}}
	snap, err := r.svc.Snapshot(context.Background(), "fpt")
	if err != nil || snap.Data.State != domain.DataClosed || snap.Technical.VolumeBasis != domain.VolumeFullDay ||
		snap.Technical.VolumeRatio20 == nil || *snap.Technical.VolumeRatio20 != 1 || snap.Technical.VolumeAsOf != "" {
		t.Fatalf("%+v %+v %v", snap.Data, snap.Technical, err)
	}
}

func TestReadingWithoutTheVolumeRatioIsNotReusedOnceItExists(t *testing.T) {
	day := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	ratio := 1.2
	old := cached{Technical: &domain.Technical{LastDate: day, LastClose: 10}}
	now := &domain.Technical{LastDate: day, LastClose: 10}
	if !reusable(old, now, domain.DataStatus{}) {
		t.Fatal("same numbers, same ratio presence: reusable")
	}
	now.VolumeRatio20 = &ratio
	if reusable(old, now, domain.DataStatus{}) {
		t.Fatal("the ratio exists now but not when the reading was written: write it again")
	}
}
