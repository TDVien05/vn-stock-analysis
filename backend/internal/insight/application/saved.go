package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
)

// holdTTL is how long a generated reading can still be saved. Saving copies what this server generated:
// the client only names it, so nobody can store text of their own as an "AI reading".
const holdTTL = 24 * time.Hour

const heldPrefix = "insight:held:"

// held is a generated reading waiting to be saved, tied to the user it was made for.
type held struct {
	UserID        string            `json:"userId"`
	Symbol        string            `json:"symbol"`
	Style         domain.Style      `json:"style"`
	Margin        bool              `json:"margin"`
	Locale        string            `json:"locale"`
	Text          string            `json:"text"`
	Model         string            `json:"model"`
	PromptVersion string            `json:"promptVersion"`
	Sections      []string          `json:"sections"`
	GeneratedAt   time.Time         `json:"generatedAt"`
	Technical     *domain.Technical `json:"technical"`
}

// hold keeps the reading for its user and returns the id to save it by. A failure only means the reading
// cannot be saved (empty id); the reading itself is still returned.
func (s *Service) hold(ctx context.Context, userID string, a in.Analysis) string {
	if userID == "" || s.Store == nil {
		return ""
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	id := hex.EncodeToString(b)
	v, err := json.Marshal(held{
		UserID: userID, Symbol: a.Symbol, Style: a.Style, Margin: a.Margin, Locale: a.Locale, Text: a.Text,
		Model: a.Model, PromptVersion: PromptVersion, Sections: a.Sections, GeneratedAt: a.GeneratedAt,
		Technical: a.Technical,
	})
	if err != nil {
		return ""
	}
	if err := s.Cache.Set(ctx, heldPrefix+id, v, holdTTL); err != nil {
		s.Log.Warn("hold reading failed", "symbol", a.Symbol, "err", err)
		return ""
	}
	return id
}

func validToken(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// Save stores a held reading for the user who asked for it.
func (s *Service) Save(ctx context.Context, userID, readingID string) (domain.SavedReading, error) {
	if !validToken(readingID) {
		return domain.SavedReading{}, domain.ErrReadingExpired
	}
	b, ok, err := s.Cache.Get(ctx, heldPrefix+readingID)
	if err != nil {
		return domain.SavedReading{}, err
	}
	var h held
	if !ok || json.Unmarshal(b, &h) != nil || h.UserID != userID {
		return domain.SavedReading{}, domain.ErrReadingExpired
	}
	n, err := s.Store.Count(ctx, userID)
	if err != nil {
		return domain.SavedReading{}, err
	}
	r := domain.SavedReading{
		UserID: userID, Symbol: h.Symbol, Style: h.Style, Margin: h.Margin, Locale: h.Locale, Text: h.Text,
		Model: h.Model, PromptVersion: h.PromptVersion, Sections: h.Sections, GeneratedAt: h.GeneratedAt,
		Technical: h.Technical,
	}
	if n >= s.MaxSaved {
		return domain.SavedReading{}, domain.ErrSaveLimit
	}
	return s.Store.Insert(ctx, r, readingID)
}

func (s *Service) Saved(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error) {
	if symbol != "" {
		sym, err := domain.NormalizeSymbol(symbol)
		if err != nil {
			return nil, err
		}
		symbol = sym
	}
	return s.Store.List(ctx, userID, symbol)
}

func (s *Service) SavedOne(ctx context.Context, userID, id string) (domain.SavedReading, error) {
	return s.Store.Get(ctx, userID, id)
}

func (s *Service) DeleteSaved(ctx context.Context, userID, id string) error {
	return s.Store.Delete(ctx, userID, id)
}
