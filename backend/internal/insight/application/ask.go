package application

import (
	"context"
	"strings"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
)

// Ask answers one question about a symbol from its facts. It goes through the same checks as a reading
// (advice guard for everyone, every number against the facts, one retry) but nothing is cached or stored,
// and neither the question nor the answer is logged.
func (s *Service) Ask(ctx context.Context, q domain.Question) (in.Answer, error) {
	text, err := domain.NormalizeQuestion(q.Text)
	if err != nil {
		return in.Answer{}, err
	}
	locale := q.Locale
	if locale != "en" {
		locale = "vi"
	}
	sym, tech, data, err := s.load(ctx, q.Symbol)
	if err != nil {
		return in.Answer{}, err
	}
	if !s.Chat.Configured() {
		return in.Answer{}, domain.ErrLLMNotConfigured
	}
	user, err := askFacts(sym, text, tech, data)
	if err != nil {
		return in.Answer{}, err
	}
	reply, dropped, err := s.complete(ctx, sym, buildAskSystem(locale), user, check{tech: tech, reminder: askReminder})
	if err != nil {
		return in.Answer{}, err
	}
	if strings.TrimSpace(reply.Text) == "" {
		return in.Answer{}, domain.ErrUnverified
	}
	return in.Answer{Symbol: sym, Question: text, Text: reply.Text, Model: reply.Model, GeneratedAt: s.Now().UTC(), Data: data, Dropped: dropped}, nil
}
