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
	Store    out.SavedStore
	MaxSaved int // readings one user may keep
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
	if idx, err := s.Candles.Index(ctx); err != nil {
		s.Log.Warn("index history unavailable, reading goes on without the comparison", "symbol", sym, "err", err)
	} else {
		tech.CompareIndex(h.Candles, idx.Candles)
	}
	return sym, tech, s.dataStatus(ctx, sym, tech, h.FetchedAt), nil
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
	return in.Snapshot{Symbol: sym, Technical: tech, Data: data}, nil
}

// cached is what the cache keeps: the text with the numbers it was written from.
type cached struct {
	Text        string            `json:"text"`
	Model       string            `json:"model"`
	GeneratedAt time.Time         `json:"generatedAt"`
	Technical   *domain.Technical `json:"technical"`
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

	key := cacheKey(sym, req.Style, req.Margin, req.Verdict, locale, tech, data)
	if b, ok, err := s.Cache.Get(ctx, key); err != nil {
		s.Log.Warn("read cached reading failed", "symbol", sym, "err", err)
	} else if ok {
		var c cached
		if json.Unmarshal(b, &c) == nil {
			result.Text, result.Model, result.GeneratedAt, result.Technical = c.Text, c.Model, c.GeneratedAt, c.Technical
			result.Verdict = c.Verdict
			result.Dropped = c.Dropped
			result.ReadingID = s.hold(ctx, req.UserID, result)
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
	if b, err := json.Marshal(cached{Text: result.Text, Model: result.Model, GeneratedAt: result.GeneratedAt, Technical: tech, Verdict: result.Verdict, Dropped: result.Dropped}); err == nil {
		if err := s.Cache.Set(ctx, key, b, cacheTTL); err != nil {
			s.Log.Warn("cache reading failed", "symbol", sym, "err", err)
		}
	}
	result.ReadingID = s.hold(ctx, req.UserID, result)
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

// cacheKey changes with the prompt, the inputs of the reader and the trading day of the latest bar and whether that bar is final.
func cacheKey(sym string, st domain.Style, margin, verdict bool, locale string, tech *domain.Technical, data domain.DataStatus) string {
	h := sha256.New()
	fmt.Fprint(h, PromptVersion, "|", sym, "|", st, "|", margin, "|", verdict, "|", locale)
	fmt.Fprint(h, "|", tech.LastDate.UTC().Format("2006-01-02"), "|", tech.Bars)
	fmt.Fprint(h, "|", data.State, "|", data.SessionDate)
	fmt.Fprint(h, "|", tech.VsIndex20 != nil) // a reading written without the index is not kept once it is back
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
	}
}
