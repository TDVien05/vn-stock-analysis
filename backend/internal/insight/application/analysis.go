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
	var reply out.Reply
	if req.Verdict {
		reply, result.Verdict, err = s.completeVerdict(ctx, sym, locale, system, user, tech)
	} else {
		reply, err = s.complete(ctx, sym, system, user)
	}
	if err != nil {
		return in.Analysis{}, err
	}

	result.Text, result.Model, result.GeneratedAt, result.Technical = reply.Text, reply.Model, s.Now().UTC(), tech
	if b, err := json.Marshal(cached{Text: result.Text, Model: result.Model, GeneratedAt: result.GeneratedAt, Technical: tech, Verdict: result.Verdict}); err == nil {
		if err := s.Cache.Set(ctx, key, b, cacheTTL); err != nil {
			s.Log.Warn("cache reading failed", "symbol", sym, "err", err)
		}
	}
	result.ReadingID = s.hold(ctx, req.UserID, result)
	return result, nil
}

// complete calls the model, and once more with a reminder if the answer gave advice. Only token counts,
// cost and the guard rule are logged, never the prompt or the answer.
func (s *Service) complete(ctx context.Context, sym, system, user string) (out.Reply, error) {
	for attempt := 1; attempt <= 2; attempt++ {
		msg := user
		if attempt == 2 {
			msg += reminder
		}
		r, err := s.Chat.Complete(ctx, system, msg)
		if err != nil {
			if errors.Is(err, domain.ErrLLMNotConfigured) || errors.Is(err, domain.ErrLLMFailed) {
				return out.Reply{}, err
			}
			return out.Reply{}, fmt.Errorf("%w: %v", domain.ErrLLMFailed, err)
		}
		s.Log.Info("insight generated", "symbol", sym, "model", r.Model, "attempt", attempt,
			"prompt_tokens", r.PromptTokens, "completion_tokens", r.CompletionTokens, "cost_usd", r.CostUSD)
		if r.Text == "" {
			return out.Reply{}, fmt.Errorf("%w: empty answer", domain.ErrLLMFailed)
		}
		rule := domain.ContainsAdvice(r.Text)
		if rule < 0 {
			return r, nil
		}
		s.Log.Warn("insight answer refused by the advice guard", "symbol", sym, "rule", rule, "attempt", attempt)
	}
	return out.Reply{}, domain.ErrAdvice
}

// cacheKey changes with the prompt, the inputs of the reader and the trading day of the latest bar and whether that bar is final.
func cacheKey(sym string, st domain.Style, margin, verdict bool, locale string, tech *domain.Technical, data domain.DataStatus) string {
	h := sha256.New()
	fmt.Fprint(h, PromptVersion, "|", sym, "|", st, "|", margin, "|", verdict, "|", locale)
	fmt.Fprint(h, "|", tech.LastDate.UTC().Format("2006-01-02"), "|", tech.Bars)
	fmt.Fprint(h, "|", data.State, "|", data.SessionDate)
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

// completeVerdict is complete for the admin: a buy / not-yet conclusion is allowed, trade prices are
// not, and the conclusion must cite at least MinEvidence values that are in the facts. One retry; if the
// evidence still does not hold, the conclusion is replaced by "not enough data" rather than shown.
func (s *Service) completeVerdict(ctx context.Context, sym, locale, system, user string, tech *domain.Technical) (out.Reply, domain.Verdict, error) {
	heading := ConclusionHeading(locale)
	msg := user
	var last out.Reply
	for attempt := 1; attempt <= 2; attempt++ {
		r, err := s.Chat.Complete(ctx, system, msg)
		if err != nil {
			if errors.Is(err, domain.ErrLLMNotConfigured) || errors.Is(err, domain.ErrLLMFailed) {
				return out.Reply{}, "", err
			}
			return out.Reply{}, "", fmt.Errorf("%w: %v", domain.ErrLLMFailed, err)
		}
		s.Log.Info("insight generated", "symbol", sym, "model", r.Model, "attempt", attempt, "verdict_mode", true,
			"prompt_tokens", r.PromptTokens, "completion_tokens", r.CompletionTokens, "cost_usd", r.CostUSD)
		if r.Text == "" {
			return out.Reply{}, "", fmt.Errorf("%w: empty answer", domain.ErrLLMFailed)
		}
		problem := ""
		v := domain.Verdict("")
		if rule := domain.ContainsTradePrice(r.Text); rule >= 0 {
			problem = "it gave a price target, trade prices or a margin ratio"
			s.Log.Warn("insight answer refused by the price guard", "symbol", sym, "rule", rule, "attempt", attempt)
		} else if _, body, ok := domain.SplitConclusion(r.Text, heading); !ok {
			problem = fmt.Sprintf("the section %q is missing", heading)
		} else if v, ok = domain.ParseVerdict(body, locale); !ok {
			problem = "the first line of the conclusion is not one of the allowed verdicts"
		} else if v != domain.VerdictInsufficient {
			matched, unsupported := domain.CheckEvidence(body, tech)
			switch {
			case len(unsupported) > 0:
				problem = "the conclusion cites numbers that are not in the facts, or gives them to the wrong indicator or direction: " + strings.Join(unsupported, ", ")
			case matched < domain.MinEvidence:
				problem = fmt.Sprintf("the conclusion cites fewer than %d values from the facts", domain.MinEvidence)
			}
			if problem != "" {
				s.Log.Warn("insight verdict lacks evidence", "symbol", sym, "unsupported", len(unsupported), "matched", matched, "attempt", attempt)
			}
		}
		if problem == "" {
			return r, v, nil
		}
		last = r
		msg = user + fmt.Sprintf(verdictReminder, problem)
		if domain.ContainsTradePrice(r.Text) >= 0 {
			last.Text = "" // never shown
		}
	}
	if last.Text == "" {
		return out.Reply{}, "", domain.ErrAdvice
	}
	// No evidence, no conclusion: keep the analysis, replace the conclusion.
	before, _, _ := domain.SplitConclusion(last.Text, heading)
	note := "Các dẫn chứng mô hình đưa ra không khớp với dữ liệu đầu vào, nên không đưa ra kết luận."
	if locale == "en" {
		note = "The evidence the model gave does not match the input data, so no conclusion is given."
	}
	last.Text = strings.TrimRight(before, "\n") + "\n\n" + heading + "\n" + domain.VerdictLabels[locale][domain.VerdictInsufficient] + "\n- " + note
	return last, domain.VerdictInsufficient, nil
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
