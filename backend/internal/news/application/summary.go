package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/out"
)

type cachedSummary struct {
	Text        string           `json:"text"`
	Model       string           `json:"model"`
	GeneratedAt time.Time        `json:"generatedAt"`
	Sources     []domain.Article `json:"sources"`
}

// summaryKey changes with the prompt, the language and the set of articles read, so a new search
// result gives a new summary without deleting anything.
func summaryKey(sym, locale string, list []domain.Article) string {
	h := sha256.New()
	fmt.Fprint(h, PromptVersion, "|", sym, "|", locale)
	for _, a := range list {
		fmt.Fprint(h, "|", a.URL)
	}
	return "news:summary:" + sym + ":" + locale + ":" + hex.EncodeToString(h.Sum(nil))[:24]
}

// Summarize reads the top articles of the digest and summarizes them.
func (s *Service) Summarize(ctx context.Context, symbol, locale string) (domain.Summary, error) {
	locale = domain.NormalizeLocale(locale)
	d, err := s.Articles(ctx, symbol)
	if err != nil {
		return domain.Summary{}, err
	}
	if len(d.Articles) == 0 {
		return domain.Summary{}, domain.ErrNoNews
	}
	picked := domain.PickForSummary(d.Articles, s.Cfg.FetchCount)
	key := summaryKey(d.Symbol, locale, picked)
	if sum, ok := s.cachedSummary(ctx, key, d.Symbol, locale); ok {
		return sum, nil
	}
	if !s.Chat.Configured() {
		return domain.Summary{}, domain.ErrLLMNotConfigured
	}
	v, err, _ := s.flight.Do(key, func() (any, error) {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), summaryBudget)
		defer cancel()
		if sum, ok := s.cachedSummary(fctx, key, d.Symbol, locale); ok {
			return sum, nil
		}
		return s.summarize(fctx, d.Symbol, locale, key, picked)
	})
	if err != nil {
		return domain.Summary{}, err
	}
	return v.(domain.Summary), nil
}

func (s *Service) cachedSummary(ctx context.Context, key, sym, locale string) (domain.Summary, bool) {
	b, ok, err := s.Cache.Get(ctx, key)
	if err != nil {
		s.Log.Warn("read cached news summary failed", "symbol", sym, "err", err)
		return domain.Summary{}, false
	}
	if !ok {
		return domain.Summary{}, false
	}
	var c cachedSummary
	if json.Unmarshal(b, &c) != nil {
		return domain.Summary{}, false
	}
	return domain.Summary{Symbol: sym, Locale: locale, Text: c.Text, Model: c.Model, GeneratedAt: c.GeneratedAt, Sources: c.Sources}, true
}

func (s *Service) summarize(ctx context.Context, sym, locale, key string, picked []domain.Article) (domain.Summary, error) {
	texts := s.contents(ctx, sym, picked)
	system := buildSystem(locale)
	user := buildUser(sym, picked, texts, s.Cfg.ContentCap)
	reply, err := s.complete(ctx, sym, system, user)
	if err != nil {
		return domain.Summary{}, err
	}
	sum := domain.Summary{
		Symbol: sym, Locale: locale, Text: reply.Text, Model: reply.Model, GeneratedAt: s.Now().UTC(), Sources: picked,
	}
	urls := make([]string, len(picked))
	for i, a := range picked {
		urls[i] = a.URL
	}
	if err := s.Store.SaveSummary(ctx, out.SummaryRecord{
		Symbol: sym, Locale: locale, Text: reply.Text, URLs: urls, Model: reply.Model, PromptVersion: PromptVersion,
		PromptTokens: reply.PromptTokens, CompletionTokens: reply.CompletionTokens, CostUSD: reply.CostUSD,
	}); err != nil {
		s.Log.Warn("store news summary failed", "symbol", sym, "err", err)
	}
	if b, err := json.Marshal(cachedSummary{Text: sum.Text, Model: sum.Model, GeneratedAt: sum.GeneratedAt, Sources: picked}); err == nil {
		if err := s.Cache.Set(ctx, key, b, s.Cfg.CacheTTL); err != nil {
			s.Log.Warn("cache news summary failed", "symbol", sym, "err", err)
		}
	}
	return sum, nil
}

// contents gives the page text of each picked article: from the store when it was read recently,
// otherwise in one fetch. A page that cannot be read falls back to its snippet, and so does every
// page when the fetch quota is used up: a summary of snippets is still worth showing.
func (s *Service) contents(ctx context.Context, sym string, picked []domain.Article) map[string]string {
	urls := make([]string, len(picked))
	for i, a := range picked {
		urls[i] = a.URL
	}
	have, err := s.Store.Contents(ctx, sym, urls, s.Now().Add(-s.Cfg.ContentKeep))
	if err != nil {
		s.Log.Warn("read stored news content failed", "symbol", sym, "err", err)
		have = map[string]string{}
	}
	var missing []string
	for _, u := range urls {
		if have[u] == "" {
			missing = append(missing, u)
		}
	}
	if len(missing) == 0 {
		return have
	}
	pages, err := s.Fetch.Fetch(ctx, missing)
	if err != nil {
		s.Log.Warn("fetch news pages failed, summarizing snippets", "symbol", sym, "urls", len(missing), "err", err)
		return have
	}
	for _, p := range pages {
		text := domain.ArticleBody(p.Text)
		if text == "" {
			continue
		}
		have[p.URL] = text
		if err := s.Store.SaveContent(ctx, sym, p.URL, text); err != nil {
			s.Log.Warn("store news content failed", "symbol", sym, "err", err)
		}
	}
	s.Log.Info("news pages fetched", "symbol", sym, "asked", len(missing), "read", len(pages))
	return have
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
		s.Log.Info("news summary generated", "symbol", sym, "model", r.Model, "attempt", attempt,
			"prompt_tokens", r.PromptTokens, "completion_tokens", r.CompletionTokens, "cost_usd", r.CostUSD)
		if r.Text == "" {
			return out.Reply{}, fmt.Errorf("%w: empty answer", domain.ErrLLMFailed)
		}
		rule := s.Guard(r.Text)
		if rule < 0 {
			return r, nil
		}
		s.Log.Warn("news summary refused by the advice guard", "symbol", sym, "rule", rule, "attempt", attempt)
	}
	return out.Reply{}, domain.ErrAdvice
}
