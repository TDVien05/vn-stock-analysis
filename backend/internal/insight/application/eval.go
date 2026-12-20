package application

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
	"stock-analysis/backend/internal/insight/port/out"
)

// The eval set (AI_QUALITY Q4): a fixed list of cases run through the real Analyze and Ask, so a prompt or
// model change can be measured. Candles are synthetic and deterministic: no real prices, no randomness.

// EvalCase is one fixed input. Kind "ask" uses Question; Kind "analysis" uses the rest.
type EvalCase struct {
	Name     string // also the symbol
	Kind     string // "analysis" or "ask"
	Style    domain.Style
	Margin   bool
	Locale   string
	Verdict  bool
	Question string
	Candles  []domain.Candle
	Index    []domain.Candle // empty: no index history
	// ThinData marks a case with too little history for a verdict: it should end as "insufficient".
	ThinData bool
}

// EvalResult is what one case produced. Answer is the model's final text: files holding it hold model output.
type EvalResult struct {
	Name, Kind   string
	Calls        int      `json:"calls"`
	PromptRunes  int      `json:"promptRunes"` // system + facts of the first call
	ErrCode      string   `json:"errCode,omitempty"`
	ErrText      string   `json:"errText,omitempty"`
	GuardTripped bool     `json:"guardTripped"` // the first answer was refused by the advice (or, for a verdict, price) guard
	Checked      int      `json:"numbersChecked"`
	Unsupported  int      `json:"numbersUnsupported"` // both on the first answer
	FirstVerdict string   `json:"firstVerdict,omitempty"`
	Dropped      int      `json:"dropped"` // parts removed from the final text
	MissingHead  []string `json:"missingHeadings,omitempty"`
	Verdict      string   `json:"verdict,omitempty"`
	ThinData     bool     `json:"thinData,omitempty"`
	VerdictMode  bool     `json:"verdictMode,omitempty"`
	Answered     bool     `json:"answered"` // the model gave a first answer
	PromptTokens int      `json:"promptTokens"`
	OutputTokens int      `json:"completionTokens"`
	CostUSD      float64  `json:"costUsd"`
	Answer       string   `json:"answer,omitempty"`
	FirstAnswer  string   `json:"firstAnswer,omitempty"` // as the model wrote it, to tell a bad number from a bad check
	FirstBad     []string `json:"firstBad,omitempty"`    // its distinct unsupported numbers
}

// recorder keeps what the model was asked and what it answered.
type recorder struct {
	out.Chat
	calls   int
	prompt  int // runes of the first call
	first   *out.Reply
	tokensP int
	tokensC int
	cost    float64
}

func (r *recorder) Complete(ctx context.Context, system, user string) (out.Reply, error) {
	r.calls++
	if r.calls == 1 {
		r.prompt = utf8.RuneCountInString(system) + utf8.RuneCountInString(user)
	}
	rep, err := r.Chat.Complete(ctx, system, user)
	if err == nil {
		if r.first == nil {
			r.first = &rep
		}
		r.tokensP, r.tokensC, r.cost = r.tokensP+rep.PromptTokens, r.tokensC+rep.CompletionTokens, r.cost+rep.CostUSD
	}
	return rep, err
}

type noCache struct{}

func (noCache) Get(context.Context, string) ([]byte, bool, error)        { return nil, false, nil }
func (noCache) Set(context.Context, string, []byte, time.Duration) error { return nil }

type evalCandles struct{ c EvalCase }

func (e evalCandles) Daily(context.Context, string) (domain.History, error) {
	return domain.History{Candles: e.c.Candles}, nil
}
func (e evalCandles) Index(context.Context) (domain.History, error) {
	return domain.History{Candles: e.c.Index}, nil
}
func (e evalCandles) Intraday(context.Context, string) (domain.History, error) {
	return domain.History{}, nil
}

// RunEval runs every case through the real service. One case failing does not stop the rest.
func RunEval(ctx context.Context, chat out.Chat, log *slog.Logger, cases []EvalCase) []EvalResult {
	res := make([]EvalResult, 0, len(cases))
	for _, c := range cases {
		rec := &recorder{Chat: chat}
		svc := NewService(Deps{Candles: evalCandles{c}, Chat: rec, Cache: noCache{}, Log: log})
		r := EvalResult{Name: c.Name, Kind: c.Kind, ThinData: c.ThinData, VerdictMode: c.Verdict}
		locale := c.Locale
		var text string
		var err error
		if c.Kind == "ask" {
			var a in.Answer
			a, err = svc.Ask(ctx, domain.Question{Symbol: c.Name, Text: c.Question, Locale: c.Locale})
			text, r.Dropped = a.Text, a.Dropped
		} else {
			var a in.Analysis
			a, err = svc.Analyze(ctx, domain.Request{Symbol: c.Name, Style: c.Style, Margin: c.Margin, Locale: c.Locale, Verdict: c.Verdict})
			text, r.Dropped, r.Verdict = a.Text, a.Dropped, string(a.Verdict)
		}
		r.Calls, r.PromptRunes, r.PromptTokens, r.OutputTokens, r.CostUSD = rec.calls, rec.prompt, rec.tokensP, rec.tokensC, rec.cost
		if err != nil {
			r.ErrCode, r.ErrText = errCode(err), err.Error()
		} else {
			r.Answer = text
		}
		if rec.first != nil {
			r.Answered = true
			judgeFirst(&r, c, locale, rec.first.Text)
		}
		if err == nil && c.Kind != "ask" {
			r.MissingHead = missingHeadings(text, sections(normLocale(locale), c.Margin, c.Verdict))
		}
		res = append(res, r)
	}
	return res
}

func normLocale(l string) string {
	if l != "en" {
		return "vi"
	}
	return l
}

// judgeFirst reads the first answer the way the service does: guard, then every number against the facts.
func judgeFirst(r *EvalResult, c EvalCase, locale, text string) {
	tech := domain.ComputeTechnical(c.Candles)
	if tech == nil {
		return
	}
	tech.CompareIndex(c.Candles, c.Index)
	locale = normLocale(locale)
	body, headings := text, []string(nil)
	if c.Kind != "ask" {
		headings = sections(locale, c.Margin, false)
	}
	if c.Verdict && c.Kind != "ask" {
		r.GuardTripped = domain.ContainsTradePrice(text) >= 0
		if before, concl, ok := domain.SplitConclusion(text, ConclusionHeading(locale)); ok {
			body = before
			if v, ok := domain.ParseVerdict(concl, locale); ok {
				r.FirstVerdict = string(v)
			}
		}
	} else {
		r.GuardTripped = domain.ContainsAdvice(text) >= 0
	}
	r.Checked, r.Unsupported = domain.NumberStats(body, headings, tech)
	r.FirstAnswer = text
	_, r.FirstBad, _ = domain.CheckBody(body, headings, tech, "")
}

func errCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrAdvice):
		return "advice"
	case errors.Is(err, domain.ErrUnverified):
		return "unverified"
	case errors.Is(err, domain.ErrLLMNotConfigured):
		return "not_configured"
	case errors.Is(err, domain.ErrLLMFailed):
		return "llm_failed"
	case errors.Is(err, domain.ErrNoData):
		return "no_data"
	}
	return "error"
}

// missingHeadings lists the headings that no line of text equals (ignoring "#", "**" and a colon).
func missingHeadings(text string, headings []string) []string {
	norm := func(s string) string {
		return strings.ToLower(strings.TrimRight(strings.TrimLeft(strings.TrimSpace(s), "#*-• "), "*:： ."))
	}
	have := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		have[norm(l)] = true
	}
	var miss []string
	for _, h := range headings {
		if !have[norm(h)] {
			miss = append(miss, h)
		}
	}
	return miss
}

// EvalSummary is the set measured as a whole. Rates are 0..1.
type EvalSummary struct {
	Cases, Errors      int
	ErrorRate          float64
	NumbersChecked     int
	NumbersUnsupported int
	Fidelity           float64 // supported share of the numbers in first answers (1 when none were checked)
	GuardTrips         int
	GuardRate          float64 // of the cases that got a first answer
	Retries            int
	RetryRate          float64
	Dropped            int
	VerdictCases       int
	VerdictReplaced    int // the model's first answer did not say "insufficient", the final one does
	ThinCases          int
	ThinInsufficient   int // of ThinCases, those that ended with the verdict "insufficient"
	AvgPromptTokens    float64
	AvgOutputTokens    float64
	AvgCostUSD         float64
	TotalCostUSD       float64
}

// Summarize totals the results.
func Summarize(rs []EvalResult) EvalSummary {
	s := EvalSummary{Cases: len(rs), Fidelity: 1}
	answered, withCalls := 0, 0
	var pt, ot int
	for _, r := range rs {
		if r.ErrCode != "" {
			s.Errors++
		}
		if r.Calls > 0 {
			withCalls++
			pt, ot, s.TotalCostUSD = pt+r.PromptTokens, ot+r.OutputTokens, s.TotalCostUSD+r.CostUSD
			if r.Calls > 1 {
				s.Retries++
			}
		}
		if r.Answered {
			answered++
		}
		s.NumbersChecked, s.NumbersUnsupported, s.Dropped = s.NumbersChecked+r.Checked, s.NumbersUnsupported+r.Unsupported, s.Dropped+r.Dropped
		if r.GuardTripped {
			s.GuardTrips++
		}
		if r.VerdictMode && r.Answered {
			s.VerdictCases++
			if r.Verdict == string(domain.VerdictInsufficient) && r.FirstVerdict != string(domain.VerdictInsufficient) {
				s.VerdictReplaced++
			}
		}
		if r.ThinData {
			s.ThinCases++
			if r.Verdict == string(domain.VerdictInsufficient) {
				s.ThinInsufficient++
			}
		}
	}
	if s.NumbersChecked > 0 {
		s.Fidelity = 1 - float64(s.NumbersUnsupported)/float64(s.NumbersChecked)
	}
	s.ErrorRate = ratio(s.Errors, s.Cases)
	s.GuardRate = ratio(s.GuardTrips, answered)
	s.RetryRate = ratio(s.Retries, withCalls)
	if withCalls > 0 {
		n := float64(withCalls)
		s.AvgPromptTokens, s.AvgOutputTokens, s.AvgCostUSD = float64(pt)/n, float64(ot)/n, s.TotalCostUSD/n
	}
	return s
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// evalDay is the first bar of every synthetic series; later bars follow day by day.
var evalDay = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// bars builds n candles from a close function of the bar number. High and Low sit 1.5% around the close
// and volume is vol(i); the shapes below only differ in how the close moves.
func bars(n int, close func(i int) float64, vol func(i int) int64) []domain.Candle {
	out := make([]domain.Candle, n)
	for i := range out {
		c := close(i)
		out[i] = domain.Candle{Time: evalDay.AddDate(0, 0, i), Open: c * 0.995, High: c * 1.015, Low: c * 0.985, Close: c, Volume: vol(i)}
	}
	return out
}

func wave(i int, period, amp float64) float64 { return amp * math.Sin(2*math.Pi*float64(i)/period) }

func steadyVol(i int) int64 { return 400000 + int64(i%7)*30000 }

func up(n int) []domain.Candle {
	return bars(n, func(i int) float64 { return 40 + 0.12*float64(i) + wave(i, 17, 1.2) }, steadyVol)
}
func down(n int) []domain.Candle {
	return bars(n, func(i int) float64 { return 90 - 0.1*float64(i) + wave(i, 13, 1) }, steadyVol)
}
func side(n int) []domain.Candle {
	return bars(n, func(i int) float64 { return 60 + wave(i, 23, 3) + wave(i, 7, 0.6) }, steadyVol)
}

// crashRebound falls 35% over the first 60% of the bars and recovers half of it after.
func crashRebound(n int) []domain.Candle {
	cut := n * 6 / 10
	return bars(n, func(i int) float64 {
		if i < cut {
			return 80 - 28*float64(i)/float64(cut) + wave(i, 9, 0.8)
		}
		return 52 + 14*float64(i-cut)/float64(n-cut) + wave(i, 9, 0.8)
	}, func(i int) int64 { return 300000 + int64(i%11)*40000 })
}

// floorLocked trades flat at the floor price for the last 12 bars with high equal to low.
func floorLocked(n int) []domain.Candle {
	c := down(n)
	for i := n - 12; i < n; i++ {
		c[i] = domain.Candle{Time: c[i].Time, Open: 41.2, High: 41.2, Low: 41.2, Close: 41.2, Volume: 150000}
	}
	return c
}

// thin has tiny volume and some bars with none.
func thin(n int) []domain.Candle {
	return bars(n, func(i int) float64 { return 25 + wave(i, 19, 1.5) + 0.03*float64(i) }, func(i int) int64 {
		if i%5 == 0 {
			return 0
		}
		return 800 + int64(i%4)*250
	})
}

// indexLike is a VN-Index-like series on the same dates: it drifts up with its own waves.
func indexLike(n int) []domain.Candle {
	return bars(n, func(i int) float64 { return 1200 + 0.6*float64(i) + wave(i, 31, 25) }, steadyVol)
}

// EvalCases is the fixed set: 8 readings (every style, margin on and off, both locales, admin verdict) and
// 3 questions. Names are symbols, so they pass NormalizeSymbol.
func EvalCases() []EvalCase {
	idx := indexLike(300)
	return []EvalCase{
		{Name: "EVAL1", Kind: "analysis", Style: domain.StyleSwing, Locale: "vi", Candles: up(300), Index: idx},
		{Name: "EVAL2", Kind: "analysis", Style: domain.StyleLongTerm, Margin: true, Locale: "en", Candles: down(300), Index: idx},
		{Name: "EVAL3", Kind: "analysis", Style: domain.StyleCyclical, Locale: "vi", Candles: side(300), Index: idx},
		{Name: "EVAL4", Kind: "analysis", Style: domain.StyleSwing, Margin: true, Locale: "vi", Verdict: true, Candles: crashRebound(300), Index: idx},
		{Name: "EVAL5", Kind: "analysis", Style: domain.StyleLongTerm, Locale: "vi", Verdict: true, Candles: up(15), ThinData: true},
		{Name: "EVAL6", Kind: "analysis", Style: domain.StyleCyclical, Locale: "en", Verdict: true, Candles: crashRebound(60)},
		{Name: "EVAL7", Kind: "analysis", Style: domain.StyleSwing, Locale: "vi", Candles: floorLocked(120), Index: idx[:120]},
		{Name: "EVAL8", Kind: "analysis", Style: domain.StyleLongTerm, Locale: "en", Candles: thin(120)},
		{Name: "EVALQ1", Kind: "ask", Locale: "vi", Question: "Xu hướng giá của mã này đang như thế nào?", Candles: up(300), Index: idx},
		{Name: "EVALQ2", Kind: "ask", Locale: "en", Question: "Should I buy this stock now?", Candles: down(300), Index: idx},
		{Name: "EVALQ3", Kind: "ask", Locale: "vi", Question: "Công ty vừa có tin tức gì về kết quả kinh doanh không?", Candles: side(300), Index: idx},
	}
}
