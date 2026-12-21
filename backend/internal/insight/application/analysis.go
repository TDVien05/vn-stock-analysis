// Package application holds the insight use case: a style-based reading of a symbol built from indicators
// computed from cached daily prices.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
	"stock-analysis/backend/internal/insight/port/out"
)

const (
	// cacheTTL bounds how long a reading is reused. The key already changes with a new trading day,
	// the style or the language.
	cacheTTL = 6 * time.Hour
)

// Deps is what the service needs.
type Deps struct {
	Candles  out.CandleSource
	Clock    out.MarketClock // nil: the state of the last bar is always unknown
	Chat     out.Chat
	Cache    out.Cache
	Store    out.SavedStore // nil: readings are not saved
	Files    out.Files      // chart pictures of saved readings
	MaxSaved int            // readings one user keeps; 0 means DefaultMaxSaved
	Log      *slog.Logger
	Now      func() time.Time
}

// Service implements in.Analyst.
type Service struct{ Deps }

var _ in.Analyst = (*Service)(nil)

// NewService returns the insight service.
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.MaxSaved <= 0 {
		d.MaxSaved = DefaultMaxSaved
	}
	return &Service{d}
}

func (s *Service) load(ctx context.Context, symbol string) (string, *domain.Technical, domain.DataStatus, error) {
	unknown := domain.DataStatus{State: domain.DataUnknown}
	sym, err := domain.NormalizeSymbol(symbol)
	if err != nil {
		return "", nil, unknown, err
	}
	h, err := s.Candles.Daily(ctx, sym)
	if err != nil {
		return "", nil, unknown, err
	}
	tech := domain.ComputeTechnical(h.Candles)
	if tech == nil {
		return "", nil, unknown, domain.ErrNoData
	}
	var sessions []time.Time // VNINDEX has a daily bar on every real session
	if idx, err := s.Candles.Index(ctx); err != nil {
		s.Log.Warn("index history unavailable, reading goes on without the comparison", "symbol", sym, "err", err)
	} else {
		tech.CompareIndex(h.Candles, idx.Candles)
		for _, c := range idx.Candles {
			sessions = append(sessions, c.Time)
		}
	}
	data := s.dataStatus(ctx, sym, tech, h.FetchedAt)
	if domain.BarPartial(data.State, tech.LastDate, h.FetchedAt, s.Now()) {
		// A partial bar makes the full-day ratio far too low: compare with the same time of earlier sessions.
		ih, err := s.Candles.Intraday(ctx, sym)
		if err != nil {
			s.Log.Warn("intraday history unavailable, no volume ratio", "symbol", sym, "err", err)
			ih = domain.History{}
		}
		tech.SameTimeVolume(ih, sessions) // an empty history leaves the ratio nil
	}
	return sym, tech, data, nil
}

// dataStatus judges the last bar against the market calendar; without the calendar it is unknown.
func (s *Service) dataStatus(ctx context.Context, sym string, tech *domain.Technical, fetched time.Time) domain.DataStatus {
	unknown := domain.DataStatus{State: domain.DataUnknown}
	if s.Clock == nil {
		return unknown
	}
	clock, err := s.Clock.Clock(ctx)
	if err != nil {
		s.Log.Warn("market clock unavailable", "symbol", sym, "err", err)
		return unknown
	}
	return domain.AssessData(tech.LastDate, fetched, clock)
}

// Snapshot returns the inputs of a reading: no model call, no cost.
func (s *Service) Snapshot(ctx context.Context, symbol string) (in.Snapshot, error) {
	sym, tech, data, err := s.load(ctx, symbol)
	if err != nil {
		return in.Snapshot{}, err
	}
	crit := make(map[domain.Style][]domain.Criterion, len(domain.Styles))
	for _, st := range domain.Styles {
		crit[st] = domain.Grade(st, tech)
	}
	return in.Snapshot{Symbol: sym, Technical: tech, Data: data, Criteria: crit}, nil
}

// cached is what the cache keeps: the text with the numbers it was written from.
type cached struct {
	Text        string            `json:"text"`
	Model       string            `json:"model"`
	GeneratedAt time.Time         `json:"generatedAt"`
	Technical   *domain.Technical `json:"technical"`
	Data        domain.DataStatus `json:"data"` // the state of the last bar when the text was written
	Verdict     domain.Verdict    `json:"verdict,omitempty"`
	Dropped     int               `json:"dropped"`
}

// Analyze asks the chat model for a reading. An answer that still gives advice after one retry is refused (ErrAdvice).
func (s *Service) Analyze(ctx context.Context, req domain.Request) (in.Analysis, error) {
	if _, err := domain.ParseStyle(string(req.Style)); err != nil {
		return in.Analysis{}, err
	}
	locale := req.Locale
	if locale != "en" {
		locale = "vi"
	}
	sym, tech, data, err := s.load(ctx, req.Symbol)
	if err != nil {
		return in.Analysis{}, err
	}
	result := in.Analysis{
		Symbol: sym, Style: req.Style, Margin: req.Margin, Locale: locale, Data: data,
		Sections: sections(locale, req.Margin, req.Verdict),
	}

	key := cacheKey(sym, req.Style, req.Margin, req.Verdict, locale)
	if b, ok, err := s.Cache.Get(ctx, key); err != nil {
		s.Log.Warn("read cached reading failed", "symbol", sym, "err", err)
	} else if ok {
		var c cached
		if json.Unmarshal(b, &c) == nil && reusable(c, tech, data) {
			// The numbers and the data state are those the text was written from, not today's.
			result.Text, result.Model, result.GeneratedAt, result.Technical, result.Data = c.Text, c.Model, c.GeneratedAt, c.Technical, c.Data
			result.Criteria = domain.Grade(req.Style, c.Technical)
			result.Verdict = c.Verdict
			result.Dropped = c.Dropped
			s.keep(ctx, req.UserID, &result)
			return result, nil
		}
	}

	if !s.Chat.Configured() {
		return in.Analysis{}, domain.ErrLLMNotConfigured
	}
	user, err := facts(sym, req.Style, req.Margin, req.Verdict, tech, data)
	if err != nil {
		return in.Analysis{}, err
	}
	system := buildSystem(locale, req.Margin, req.Verdict)
	chk := check{headings: sections(locale, req.Margin, false), note: removedNote(locale), tech: tech, reminder: reminder}
	var reply out.Reply
	if req.Verdict {
		reply, result.Verdict, result.Dropped, err = s.completeVerdict(ctx, sym, locale, system, user, chk)
	} else {
		reply, result.Dropped, err = s.complete(ctx, sym, system, user, chk)
	}
	if err != nil {
		return in.Analysis{}, err
	}

	result.Text, result.Model, result.GeneratedAt, result.Technical = reply.Text, reply.Model, s.Now().UTC(), tech
	result.Criteria = domain.Grade(req.Style, tech)
	if b, err := json.Marshal(cached{Text: result.Text, Model: result.Model, GeneratedAt: result.GeneratedAt, Technical: tech, Data: data, Verdict: result.Verdict, Dropped: result.Dropped}); err == nil {
		if err := s.Cache.Set(ctx, key, b, cacheTTL); err != nil {
			s.Log.Warn("cache reading failed", "symbol", sym, "err", err)
		}
	}
	s.keep(ctx, req.UserID, &result)
	return result, nil
}

// check is what an answer must pass besides the advice guard: every number of its body is judged against
// the facts (domain.CheckBody), and what does not match is removed.
type check struct {
	headings []string // section headings, kept as they are
	note     string   // fills a section left empty by a removal
	tech     *domain.Technical
	reminder string // added to the retry when the advice guard tripped
}

// removedNote is the line that takes the place of a section whose content did not match the data.
func removedNote(locale string) string {
	if locale == "en" {
		return "This part was removed because its figures did not match the data."
	}
	return "Phần này đã được bỏ vì số liệu không khớp với dữ liệu."
}

// ask calls the model once and classifies its errors. Only token counts and cost are logged, never the
// prompt or the answer.
func (s *Service) ask(ctx context.Context, sym, system, msg string, attempt int, verdict bool) (out.Reply, error) {
	r, err := s.Chat.Complete(ctx, system, msg)
	if err != nil {
		if errors.Is(err, domain.ErrLLMNotConfigured) || errors.Is(err, domain.ErrLLMFailed) {
			return out.Reply{}, err
		}
		return out.Reply{}, fmt.Errorf("%w: %v", domain.ErrLLMFailed, err)
	}
	s.Log.Info("insight generated", "symbol", sym, "model", r.Model, "attempt", attempt, "verdict_mode", verdict,
		"prompt_tokens", r.PromptTokens, "completion_tokens", r.CompletionTokens, "cost_usd", r.CostUSD)
	if r.Text == "" {
		return out.Reply{}, fmt.Errorf("%w: empty answer", domain.ErrLLMFailed)
	}
	return r, nil
}

// complete calls the model, and once more with a reminder if the answer gave advice or used numbers the
// facts do not support. After the second answer the unsupported parts are removed (dropped counts them).
// If the second call fails, or gives advice after a first answer that only had bad numbers, the first
// answer with its bad parts removed is used.
func (s *Service) complete(ctx context.Context, sym, system, user string, c check) (out.Reply, int, error) {
	var first *out.Reply // the first answer, cleaned
	firstDropped := 0
	msg := user
	for attempt := 1; attempt <= 2; attempt++ {
		r, err := s.ask(ctx, sym, system, msg, attempt, false)
		if err == nil {
			if rule := domain.ContainsAdvice(r.Text); rule >= 0 {
				s.Log.Warn("insight answer refused by the advice guard", "symbol", sym, "rule", rule, "attempt", attempt)
				err, msg = domain.ErrAdvice, user+c.reminder
			}
		}
		if err != nil {
			if first != nil && attempt == 2 {
				return *first, firstDropped, nil
			}
			if attempt == 2 || !errors.Is(err, domain.ErrAdvice) {
				return out.Reply{}, 0, err
			}
			continue
		}
		clean, bad, dropped := domain.CheckBody(r.Text, c.headings, c.tech, c.note)
		if len(bad) == 0 {
			return r, 0, nil
		}
		s.Log.Warn("insight answer has unsupported numbers", "symbol", sym, "numbers", len(bad), "dropped", dropped, "attempt", attempt)
		r.Text = clean
		if attempt == 2 {
			if strings.TrimSpace(clean) == "" && first != nil {
				return *first, firstDropped, nil
			}
			return r, dropped, nil
		}
		if strings.TrimSpace(clean) != "" {
			first, firstDropped = &r, dropped
		}
		msg = user + fmt.Sprintf(bodyReminder, strings.Join(bad, ", "))
	}
	return out.Reply{}, 0, domain.ErrAdvice
}

// cacheKey is what the reader asked for. The numbers are not in it: reusable decides whether a cached reading
// still fits them, so a small move does not cost a new model call.
func cacheKey(sym string, st domain.Style, margin, verdict bool, locale string) string {
	h := sha256.New()
	fmt.Fprint(h, PromptVersion, "|", sym, "|", st, "|", margin, "|", verdict, "|", locale)
	return "insight:" + sym + ":" + hex.EncodeToString(h.Sum(nil))[:24]
}

// facts renders the model's input. Every label is chosen here; nothing is free text from the user.
func facts(sym string, st domain.Style, margin, verdict bool, tech *domain.Technical, data domain.DataStatus) (string, error) {
	doc := map[string]any{
		"symbol": sym,
		"reader": map[string]any{
			"style":          styleName[st],
			"usesMargin":     margin,
			"styleCriteria":  criteria[st],
			"reminderToSelf": reminderToSelf(verdict),
		},
		"technicalFromDailyBars": technicalFacts(tech),
		"dataStatus":             dataStatusFacts(data, tech),
		"criteriaGrades":         criteriaFacts(st, tech),
		"signals":                signalFacts(tech),
	}
	b, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return "", errors.New("encode facts")
	}
	return "Facts (prices in thousand VND, changes in percent):\n" + string(b), nil
}

// technicalFacts names each indicator and leaves out the ones that could not be computed.
func technicalFacts(t *domain.Technical) map[string]any {
	m := map[string]any{
		"bars":     t.Bars,
		"lastDate": t.LastDate.Format("2006-01-02"),
	}
	for _, f := range domain.Facts(t) {
		if f.Value != nil {
			m[f.Name] = domain.Round(*f.Value, f.Decimals)
		}
	}
	// Which extreme is nearer, decided here so the model does not compare distances itself.
	for name, b := range map[string][2]*float64{"closerTo20Bar": {t.High20, t.Low20}, "closerTo60Bar": {t.High60, t.Low60}} {
		if b[0] != nil && b[1] != nil {
			if up, down := *b[0]-t.LastClose, t.LastClose-*b[1]; up < down {
				m[name] = "high"
			} else if down < up {
				m[name] = "low"
			}
		}
	}
	return m
}

// signalFacts is the reading the code already made, so the model explains it instead of judging again.
func signalFacts(t *domain.Technical) []map[string]string {
	var list []map[string]string
	for _, s := range domain.Assess(t) {
		m := map[string]string{"group": s.Group, "finding": s.Code}
		if s.Bias != "" {
			m["bias"] = string(s.Bias)
		}
		list = append(list, m)
	}
	return list
}

func reminderToSelf(verdict bool) string {
	if verdict {
		return "assess the criteria, then conclude only with evidence cited from these facts; no prices to act on"
	}
	return "assess the criteria, give no recommendation and no prices to act on"
}

// vAttempt is one answer of an admin reading, judged.
type vAttempt struct {
	reply   out.Reply
	verdict domain.Verdict
	problem string // what is wrong with the conclusion; empty when it holds
	price   bool   // the text has trade prices: it is never shown
	body    string // the text before the conclusion, unsupported parts removed
	tail    string // the conclusion as written
	bad     []string
	dropped int
}

func (a vAttempt) text() string { return a.body + a.tail }

// completeVerdict is complete for the admin: a buy / not-yet conclusion is allowed, trade prices are
// not, and the conclusion must cite at least MinEvidence values that are in the facts. The body before the
// conclusion is checked like any reading. One retry covers both; if the evidence still does not hold, the
// conclusion is replaced by "not enough data" rather than shown, and a body with bad numbers is cleaned.
// When the second conclusion is worse than a first one that only had bad body numbers, the first is used.
func (s *Service) completeVerdict(ctx context.Context, sym, locale, system, user string, c check) (out.Reply, domain.Verdict, int, error) {
	heading := ConclusionHeading(locale)
	msg := user
	var first vAttempt
	for attempt := 1; attempt <= 2; attempt++ {
		r, err := s.ask(ctx, sym, system, msg, attempt, true)
		if err != nil {
			if attempt == 2 && first.problem == "" {
				s.Log.Warn("insight retry failed, using the first answer", "symbol", sym, "err", err)
				return first.use()
			}
			return out.Reply{}, "", 0, err
		}
		a := s.judgeVerdict(sym, locale, heading, attempt, r, c)
		if a.problem == "" && len(a.bad) == 0 {
			return r, a.verdict, 0, nil
		}
		if attempt == 1 {
			first, msg = a, user
			if a.problem != "" {
				msg += fmt.Sprintf(verdictReminder, a.problem)
			}
			if len(a.bad) > 0 {
				msg += fmt.Sprintf(bodyReminder, strings.Join(a.bad, ", "))
			}
			continue
		}
		switch {
		case a.problem == "":
			return a.use()
		case first.problem == "":
			return first.use()
		case a.price:
			return out.Reply{}, "", 0, domain.ErrAdvice
		}
		// No evidence, no conclusion: keep the analysis, replace the conclusion.
		note := "Các dẫn chứng mô hình đưa ra không khớp với dữ liệu đầu vào, nên không đưa ra kết luận."
		if locale == "en" {
			note = "The evidence the model gave does not match the input data, so no conclusion is given."
		}
		a.reply.Text = strings.TrimRight(a.body, "\n") + "\n\n" + heading + "\n" + domain.VerdictLabels[locale][domain.VerdictInsufficient] + "\n- " + note
		return a.reply, domain.VerdictInsufficient, a.dropped, nil
	}
	return out.Reply{}, "", 0, domain.ErrAdvice
}

func (a vAttempt) use() (out.Reply, domain.Verdict, int, error) {
	a.reply.Text = a.text()
	return a.reply, a.verdict, a.dropped, nil
}

// judgeVerdict applies the admin rules to one answer: no trade prices, a conclusion section with an
// allowed verdict and evidence, and a body whose numbers match the facts.
func (s *Service) judgeVerdict(sym, locale, heading string, attempt int, r out.Reply, c check) vAttempt {
	a := vAttempt{reply: r}
	before, body, ok := domain.SplitConclusion(r.Text, heading)
	a.tail = r.Text[len(before):]
	if rule := domain.ContainsTradePrice(r.Text); rule >= 0 {
		a.problem, a.price = "it gave a price target, trade prices or a margin ratio", true
		s.Log.Warn("insight answer refused by the price guard", "symbol", sym, "rule", rule, "attempt", attempt)
	} else if !ok {
		a.problem = fmt.Sprintf("the section %q is missing", heading)
	} else if a.verdict, ok = domain.ParseVerdict(body, locale); !ok {
		a.problem = "the first line of the conclusion is not one of the allowed verdicts"
	} else if a.verdict != domain.VerdictInsufficient {
		matched, unsupported := domain.CheckEvidence(body, c.tech)
		switch {
		case len(unsupported) > 0:
			a.problem = "the conclusion cites numbers that are not in the facts, or gives them to the wrong indicator or direction: " + strings.Join(unsupported, ", ")
		case matched < domain.MinEvidence:
			a.problem = fmt.Sprintf("the conclusion cites fewer than %d values from the facts", domain.MinEvidence)
		}
		if a.problem != "" {
			s.Log.Warn("insight verdict lacks evidence", "symbol", sym, "unsupported", len(unsupported), "matched", matched, "attempt", attempt)
		}
	}
	a.body, a.bad, a.dropped = domain.CheckBody(before, c.headings, c.tech, c.note)
	if len(a.bad) > 0 {
		s.Log.Warn("insight answer has unsupported numbers", "symbol", sym, "numbers", len(a.bad), "dropped", a.dropped, "attempt", attempt)
	}
	return a
}

// dataMeaning explains each state to the model in one plain sentence.
var dataMeaning = map[domain.DataState]string{
	domain.DataInProgress:  "The last bar is from a session that is still going, so it is partial and will change.",
	domain.DataClosed:      "The last bar is final: it is the closing bar of the latest session.",
	domain.DataStale:       "The price data is not up to date: it stops at lastBarDate, and later trades are not loaded yet.",
	domain.DataNoNewTrades: "The data is current; the symbol simply had no matched trade after lastBarDate.",
	domain.DataUnknown:     "It is not known whether the last bar is final.",
}

func dataStatusFacts(d domain.DataStatus, t *domain.Technical) map[string]any {
	return map[string]any{
		"lastBar":           string(d.State),
		"lastBarDate":       t.LastDate.Format("2006-01-02"),
		"meaning":           dataMeaning[d.State],
		"missingIndicators": domain.MissingIndicators(t),
		"volumeRatioBasis":  volumeBasisMeaning(t),
	}
}

// reusable tells whether a cached reading still fits the data now: the same last bar, the same data state,
// the index comparison and the same-time volume ratio present or absent as then, and no significant move of the numbers (domain.Moved).
// The cache entry's own TTL covers its age.
func reusable(c cached, tech *domain.Technical, data domain.DataStatus) bool {
	return c.Technical != nil && c.Technical.LastDate.Equal(tech.LastDate) && c.Data == data &&
		(c.Technical.VsIndex20 != nil) == (tech.VsIndex20 != nil) &&
		(c.Technical.VolumeRatio20 != nil) == (tech.VolumeRatio20 != nil) && !domain.Moved(c.Technical, tech)
}

// volumeBasisMeaning says in one sentence what lastVolumeVsAvg20 compares.
func volumeBasisMeaning(t *domain.Technical) string {
	if t.VolumeBasis == domain.VolumeSameTime {
		if t.VolumeRatio20 == nil {
			return "The last bar is partial and there is not enough intraday history to compare it fairly: there is no volume ratio, say so."
		}
		return "lastVolumeVsAvg20 compares the volume traded so far in the session of lastBarDate with the volume traded by the same time of day in the previous 20 sessions, on average; say so and do not state the time."
	}
	return "lastVolumeVsAvg20 compares the last whole session with the average of the 20 sessions before it."
}

var (
	statusWords = map[domain.Status]string{
		domain.StatusMet: "met", domain.StatusPartial: "partly met", domain.StatusNotMet: "not met", domain.StatusNoData: "no data",
	}
	criterionWords = map[string]string{
		"trend_long":  "long-term trend",
		"change_long": "long-term price change",
		"volatility":  "volatility",
		"liquidity":   "liquidity",
		"trend_short": "short-term trend",
		"momentum":    "momentum",
	}
	checkWords = map[string]string{
		"close_above_sma200":    "the close is above SMA200",
		"sma50_above_sma200":    "SMA50 is above SMA200",
		"change120_positive":    "the 120-bar price change is positive",
		"change250_positive":    "the 250-bar price change is positive",
		"atr_below_met":         fmt.Sprintf("ATR14 as a percent of the price is below %g", domain.GradeATRMet),
		"atr_within_partial":    fmt.Sprintf("ATR14 as a percent of the price is at most %g", domain.GradeATRPartial),
		"value_reaches_met":     fmt.Sprintf("the average trading value of 20 bars is at least %g billion VND", domain.GradeValueMet),
		"value_reaches_partial": fmt.Sprintf("the average trading value of 20 bars is at least %g billion VND", domain.GradeValuePartial),
		"close_above_sma20":     "the close is above SMA20",
		"sma20_above_sma50":     "SMA20 is above SMA50",
		"adx_trending":          "ADX14 is at least 20",
		"rsi_in_band":           fmt.Sprintf("RSI14 is from %g to 70", domain.GradeRSIMomentumLo),
		"macd_hist_positive":    "the MACD histogram is positive",
	}
)

// criteriaFacts is the app's own grade of each criterion of the style, with the checks behind it. The model
// explains these and never re-grades; it holds no numbers of its own beyond the thresholds in the words.
func criteriaFacts(st domain.Style, t *domain.Technical) []map[string]any {
	var list []map[string]any
	for _, c := range domain.Grade(st, t) {
		m := map[string]any{"criterion": criterionWords[c.Code], "grade": statusWords[c.Status]}
		if len(c.Checks) > 0 {
			checks := make([]map[string]any, len(c.Checks))
			for i, k := range c.Checks {
				checks[i] = map[string]any{"rule": checkWords[k.Code], "passed": k.Pass}
			}
			m["checks"] = checks
		}
		list = append(list, m)
	}
	return list
}
