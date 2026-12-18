// Package application implements the trading journal use cases.
package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/in"
	"stock-analysis/backend/internal/journal/port/out"
)

// Settings are the limits of one journal.
type Settings struct {
	MaxTrades     int
	MaxImageBytes int
	MaxImagesEach int
}

// Deps is what the service needs.
type Deps struct {
	Repo    out.Repository
	Files   out.Files
	Symbols out.Symbols
	Prices  out.Prices
	Chat    out.Chat
	Guard   out.AdviceGuard
	Cfg     Settings
	Log     *slog.Logger
	Now     func() time.Time
}

// Service implements in.UseCase.
type Service struct{ d Deps }

var _ in.UseCase = (*Service)(nil)

// NewService builds the service.
func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Service{d: d}
}

var vnZone = time.FixedZone("ICT", 7*3600)

// today is the current Vietnamese calendar date as UTC midnight, the form trade dates have.
func (s *Service) today() time.Time {
	y, m, d := s.d.Now().In(vnZone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// check normalizes and validates a trade before it goes to the ledger.
func (s *Service) check(ctx context.Context, t *domain.Trade) error {
	t.Normalize()
	if err := t.Validate(s.today()); err != nil {
		return err
	}
	ok, err := s.d.Symbols.Exists(ctx, t.Symbol)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrUnknownSymbol
	}
	return nil
}

// Create adds a trade. A sale of more shares than held on that date is refused.
func (s *Service) Create(ctx context.Context, userID string, t domain.Trade) (domain.Trade, error) {
	if err := s.check(ctx, &t); err != nil {
		return domain.Trade{}, err
	}
	t.UserID, t.CreatedAt = userID, s.d.Now()
	var saved domain.Trade
	err := s.d.Repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		all, err := l.Trades(ctx)
		if err != nil {
			return err
		}
		if len(all) >= s.d.Cfg.MaxTrades {
			return domain.ErrTooManyTrades
		}
		if _, _, err := domain.Replay(append(all, t)); err != nil {
			return err
		}
		saved, err = l.Insert(ctx, t)
		return err
	})
	return saved, err
}

// Update replaces a trade. The whole ledger is checked: moving an old purchase can leave a later sale
// without shares.
func (s *Service) Update(ctx context.Context, userID, id string, t domain.Trade) (domain.Trade, error) {
	if err := s.check(ctx, &t); err != nil {
		return domain.Trade{}, err
	}
	t.ID, t.UserID = id, userID
	var saved domain.Trade
	err := s.d.Repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		all, err := l.Trades(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(x domain.Trade) bool { return x.ID == id })
		if i < 0 {
			return domain.ErrNotFound
		}
		t.CreatedAt = all[i].CreatedAt
		all[i] = t
		if _, _, err := domain.Replay(all); err != nil {
			return err
		}
		saved, err = l.Update(ctx, t)
		return err
	})
	return saved, err
}

// Delete removes a trade and its images.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	all, err := s.d.Repo.Trades(ctx, userID)
	if err != nil {
		return err
	}
	var images []domain.Image
	err = s.d.Repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		trades, err := l.Trades(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(trades, func(x domain.Trade) bool { return x.ID == id })
		if i < 0 {
			return domain.ErrNotFound
		}
		if _, _, err := domain.Replay(slices.Delete(trades, i, i+1)); err != nil {
			return err
		}
		return l.Delete(ctx, id)
	})
	if err != nil {
		return err
	}
	if i := slices.IndexFunc(all, func(x domain.Trade) bool { return x.ID == id }); i >= 0 {
		images = all[i].Images
	}
	for _, img := range images {
		s.removeFile(ctx, img.ObjectKey)
	}
	return nil
}

func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.d.Files.Delete(ctx, key); err != nil {
		s.d.Log.WarnContext(ctx, "journal image left in storage", "err", err)
	}
}

// AddImage stores a chart screenshot and attaches it to the user's trade.
func (s *Service) AddImage(ctx context.Context, userID, tradeID string, data []byte) (domain.Image, error) {
	if len(data) > s.d.Cfg.MaxImageBytes {
		return domain.Image{}, domain.ErrImageTooLarge
	}
	kind := domain.ImageType(data)
	if kind == "" {
		return domain.Image{}, domain.ErrImageType
	}
	owned := func(trades []domain.Trade) (domain.Trade, error) {
		for _, t := range trades {
			if t.ID == tradeID {
				return t, nil
			}
		}
		return domain.Trade{}, domain.ErrNotFound
	}
	// Ownership and the count are checked before anything is stored.
	all, err := s.d.Repo.Trades(ctx, userID)
	if err != nil {
		return domain.Image{}, err
	}
	t, err := owned(all)
	if err != nil {
		return domain.Image{}, err
	}
	if len(t.Images) >= s.d.Cfg.MaxImagesEach {
		return domain.Image{}, domain.ErrTooManyImages
	}

	name := make([]byte, 16)
	if _, err := rand.Read(name); err != nil {
		return domain.Image{}, err
	}
	key := strings.Join([]string{userID, tradeID, hex.EncodeToString(name)}, "/")
	if err := s.d.Files.Put(ctx, key, data, kind); err != nil {
		return domain.Image{}, err
	}
	var saved domain.Image
	err = s.d.Repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		saved, err = l.AddImage(ctx, domain.Image{TradeID: tradeID, ObjectKey: key, ContentType: kind, Size: int64(len(data))})
		return err
	})
	if err != nil {
		s.removeFile(ctx, key)
		return domain.Image{}, err
	}
	return saved, nil
}

// Image returns one attached image of the user.
func (s *Service) Image(ctx context.Context, userID, tradeID, imageID string) (domain.Image, []byte, error) {
	img, err := s.d.Repo.Image(ctx, userID, tradeID, imageID)
	if err != nil {
		return img, nil, err
	}
	data, err := s.d.Files.Get(ctx, img.ObjectKey)
	return img, data, err
}

// DeleteImage removes one attached image.
func (s *Service) DeleteImage(ctx context.Context, userID, tradeID, imageID string) error {
	img, err := s.d.Repo.Image(ctx, userID, tradeID, imageID)
	if err != nil {
		return err
	}
	if err := s.d.Repo.DeleteImage(ctx, userID, tradeID, imageID); err != nil {
		return err
	}
	s.removeFile(ctx, img.ObjectKey)
	return nil
}

// Journal returns the user's trades, open positions and statistics. f narrows the trade list and the
// statistics; holdings are what is held now and follow only the symbol filter.
func (s *Service) Journal(ctx context.Context, userID string, f domain.Filter) (in.Journal, error) {
	all, err := s.d.Repo.Trades(ctx, userID)
	if err != nil {
		return in.Journal{}, err
	}
	positions, closed, err := domain.Replay(all)
	if errors.Is(err, domain.ErrOversell) {
		// Writes are checked, so this means the rows were changed outside the app.
		s.d.Log.ErrorContext(ctx, "journal ledger is inconsistent")
	}
	if err != nil {
		return in.Journal{}, err
	}

	j := in.Journal{Results: map[string]domain.Closed{}, Trades: []domain.Trade{}, Holdings: []in.Holding{}}
	for _, t := range all {
		if !slices.Contains(j.Symbols, t.Symbol) {
			j.Symbols = append(j.Symbols, t.Symbol)
		}
		for _, tag := range t.Tags {
			if !slices.ContainsFunc(j.Tags, func(x string) bool { return strings.EqualFold(x, tag) }) {
				j.Tags = append(j.Tags, tag)
			}
		}
	}
	slices.Sort(j.Symbols)
	slices.Sort(j.Tags)

	tagsOf := map[string][]string{} // a sell shows up under the tags it is counted in
	for _, c := range closed {
		j.Results[c.TradeID] = c
		tagsOf[c.TradeID] = c.Tags
	}
	for _, t := range slices.Backward(all) {
		tags, ok := tagsOf[t.ID]
		if !ok {
			tags = t.Tags
		}
		if f.Match(t.Symbol, t.Date, tags) {
			j.Trades = append(j.Trades, t)
		}
	}

	var picked []domain.Closed
	byTag := map[string][]domain.Closed{}
	months := map[string]int64{}
	for _, c := range closed {
		if !f.Match(c.Symbol, c.Date, c.Tags) {
			continue
		}
		picked = append(picked, c)
		for _, tag := range c.Tags {
			byTag[tag] = append(byTag[tag], c)
		}
		months[c.Date.Format("2006-01")] += c.PnL
	}
	j.Stats = domain.Summarize(picked)
	for tag, list := range byTag {
		j.ByTag = append(j.ByTag, in.TagStats{Tag: tag, Stats: domain.Summarize(list)})
	}
	slices.SortFunc(j.ByTag, func(a, b in.TagStats) int { return strings.Compare(a.Tag, b.Tag) })
	for m, v := range months {
		j.Monthly = append(j.Monthly, in.MonthPnL{Month: m, PnL: v})
	}
	slices.SortFunc(j.Monthly, func(a, b in.MonthPnL) int { return strings.Compare(a.Month, b.Month) })

	for _, p := range positions {
		if f.Symbol != "" && p.Symbol != f.Symbol {
			continue
		}
		h := in.Holding{Position: p}
		if last, ok := s.d.Prices.Last(ctx, p.Symbol); ok {
			value := last * p.Quantity
			gain := value - p.Cost
			h.Last, h.Value, h.Unrealized = &last, &value, &gain
			if p.Cost > 0 {
				pct := float64(gain) / float64(p.Cost) * 100
				h.UnrealizedPct = &pct
			}
		}
		j.Holdings = append(j.Holdings, h)
	}
	return j, nil
}
