package application

import (
	"context"
	"errors"
	"slices"

	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/in"
	"stock-analysis/backend/internal/journal/port/out"
)

// maxImportErrors is how many rejected rows an answer lists; the count is always complete.
const maxImportErrors = 50

// Export returns every trade of the user, oldest first.
func (s *Service) Export(ctx context.Context, userID string) ([]domain.Trade, error) {
	return s.d.Repo.Trades(ctx, userID)
}

func invalid(bad []domain.RowError) error {
	slices.SortStableFunc(bad, func(a, b domain.RowError) int { return a.Line - b.Line })
	e := &domain.ImportInvalid{Count: len(bad), Rows: bad}
	if len(bad) > maxImportErrors {
		e.Rows = bad[:maxImportErrors]
	}
	return e
}

// Import adds the trades of a CSV file. Rows follow the rules of Create; nothing is written unless every
// row is fine. A row equal in every field to a trade already there is skipped, counted as a multiset, so
// importing an export again adds nothing. dryRun only reports.
func (s *Service) Import(ctx context.Context, userID string, data []byte, dryRun bool) (in.ImportResult, error) {
	rows, bad, err := domain.ParseCSV(data, s.today())
	if err != nil {
		return in.ImportResult{}, err
	}
	listed := map[string]bool{} // one lookup per distinct symbol
	for _, r := range rows {
		sym := r.Trade.Symbol
		if _, done := listed[sym]; !done {
			if listed[sym], err = s.d.Symbols.Exists(ctx, sym); err != nil {
				return in.ImportResult{}, err
			}
		}
		if !listed[sym] {
			bad = append(bad, domain.RowError{Line: r.Line, Code: "unknown_symbol"})
		}
	}
	if len(bad) > 0 {
		return in.ImportResult{}, invalid(bad)
	}

	var res in.ImportResult
	err = s.d.Repo.WithLedger(ctx, userID, func(l out.Ledger) error {
		res = in.ImportResult{Rows: len(rows)}
		existing, err := l.Trades(ctx)
		if err != nil {
			return err
		}
		have := map[string]int{}
		for _, t := range existing {
			have[t.Fingerprint()]++
		}
		var add []domain.ImportRow
		for _, r := range rows {
			if k := r.Trade.Fingerprint(); have[k] > 0 {
				have[k]--
				res.Duplicates++
			} else {
				add = append(add, r)
			}
		}
		res.Added = len(add)
		if len(existing)+len(add) > s.d.Cfg.MaxTrades {
			return domain.ErrTooManyTrades
		}
		all := slices.Clone(existing)
		for _, r := range add {
			t := r.Trade
			t.UserID, t.CreatedAt = userID, s.d.Now()
			all = append(all, t)
		}
		if _, _, err := domain.Replay(all); err != nil {
			return oversold(err, existing, add)
		}
		if dryRun {
			return nil
		}
		for _, r := range add {
			if _, err := l.Insert(ctx, r.Trade); err != nil {
				return err
			}
		}
		return nil
	})
	return res, err
}

// oversold names the rows to look at: the sales of every symbol whose history no longer adds up.
func oversold(err error, existing []domain.Trade, add []domain.ImportRow) error {
	if !errors.Is(err, domain.ErrOversell) {
		return err
	}
	var bad []domain.RowError
	for _, sym := range symbolsOf(add) {
		var trades []domain.Trade
		for _, t := range existing {
			if t.Symbol == sym {
				trades = append(trades, t)
			}
		}
		var sells []domain.RowError
		for _, r := range add {
			if r.Trade.Symbol == sym {
				trades = append(trades, r.Trade)
				if r.Trade.Side == domain.Sell {
					sells = append(sells, domain.RowError{Line: r.Line, Code: "oversell"})
				}
			}
		}
		if _, _, e := domain.Replay(trades); e != nil {
			bad = append(bad, sells...)
		}
	}
	if len(bad) == 0 {
		return err // the journal was already inconsistent
	}
	return invalid(bad)
}

func symbolsOf(rows []domain.ImportRow) []string {
	var out []string
	for _, r := range rows {
		if !slices.Contains(out, r.Trade.Symbol) {
			out = append(out, r.Trade.Symbol)
		}
	}
	return out
}
