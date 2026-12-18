package application

import (
	"context"
	"strings"

	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/in"
)

// Review asks the model for the habits seen in the user's closed trades. Nothing is stored; only token
// counts and cost are logged, never the journal or the answer.
func (s *Service) Review(ctx context.Context, userID, locale string) (in.Review, error) {
	all, err := s.d.Repo.Trades(ctx, userID)
	if err != nil {
		return in.Review{}, err
	}
	_, closed, err := domain.Replay(all)
	if err != nil {
		return in.Review{}, err
	}
	if len(closed) == 0 {
		return in.Review{}, domain.ErrNothingToReview
	}
	if !s.d.Chat.Configured() {
		return in.Review{}, domain.ErrLLMNotConfigured
	}
	shape := shapeVI
	if locale == "en" {
		shape = shapeEN
	}
	system, user := systemCommon+"\n\n"+shape, facts(closed)

	for attempt := 1; attempt <= 2; attempt++ {
		r, err := s.d.Chat.Complete(ctx, system, user)
		if err != nil {
			return in.Review{}, err
		}
		rule := s.d.Guard(r.Text)
		s.d.Log.InfoContext(ctx, "journal review", "prompt", PromptVersion, "model", r.Model, "attempt", attempt,
			"tokens_in", r.PromptTokens, "tokens_out", r.CompletionTokens, "cost_usd", r.CostUSD, "guard_rule", rule)
		if rule < 0 && strings.TrimSpace(r.Text) != "" {
			return in.Review{Text: strings.TrimSpace(r.Text), Model: r.Model, Trades: min(len(closed), reviewTrades)}, nil
		}
		system = systemCommon + "\n\n" + shape + reminder
	}
	return in.Review{}, domain.ErrLLMFailed
}
