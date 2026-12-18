package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/out"
)

// memRepo is an in-memory journal of one user (enough for import tests).
type memRepo struct {
	mu     sync.Mutex
	trades []domain.Trade
	writes int
}

func (r *memRepo) Trades(context.Context, string) ([]domain.Trade, error) {
	return append([]domain.Trade(nil), r.trades...), nil
}

func (r *memRepo) WithLedger(_ context.Context, _ string, fn func(out.Ledger) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	before := append([]domain.Trade(nil), r.trades...)
	if err := fn(memLedger{r}); err != nil {
		r.trades = before
		return err
	}
	return nil
}

func (*memRepo) Image(context.Context, string, string, string) (domain.Image, error) {
	return domain.Image{}, domain.ErrNotFound
}
func (*memRepo) DeleteImage(context.Context, string, string, string) error { return domain.ErrNotFound }

type memLedger struct{ r *memRepo }

func (l memLedger) Trades(context.Context) ([]domain.Trade, error) {
	return append([]domain.Trade(nil), l.r.trades...), nil
}
func (l memLedger) Insert(_ context.Context, t domain.Trade) (domain.Trade, error) {
	l.r.writes++
	t.ID = "t" + strconv.Itoa(l.r.writes)
	l.r.trades = append(l.r.trades, t)
	return t, nil
}
func (memLedger) Update(context.Context, domain.Trade) (domain.Trade, error) {
	return domain.Trade{}, errors.New("unused")
}
func (memLedger) Delete(context.Context, string) error { return errors.New("unused") }
func (memLedger) AddImage(context.Context, domain.Image) (domain.Image, error) {
	return domain.Image{}, errors.New("unused")
}

type listedSymbols struct {
	ok    map[string]bool
	calls map[string]int
}

func (s *listedSymbols) Exists(_ context.Context, sym string) (bool, error) {
	s.calls[sym]++
	return s.ok[sym], nil
}

func newImportSvc(max int) (*Service, *memRepo, *listedSymbols) {
	repo := &memRepo{}
	syms := &listedSymbols{ok: map[string]bool{"HPG": true, "VNM": true}, calls: map[string]int{}}
	svc := NewService(Deps{Repo: repo, Symbols: syms, Cfg: Settings{MaxTrades: max}, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now: func() time.Time { return time.Date(2026, 6, 1, 5, 0, 0, 0, time.UTC) }})
	return svc, repo, syms
}

const csvHead = "date,symbol,side,price,quantity\n"

func TestImportAddsAndSkipsDuplicatesAsMultiset(t *testing.T) {
	svc, repo, syms := newImportSvc(100)
	ctx := context.Background()
	file := csvHead + "2026-03-02,HPG,buy,25000,100\n2026-03-02,HPG,buy,25000,100\n2026-03-03,VNM,buy,60000,10\n"

	dry, err := svc.Import(ctx, "u", []byte(file), true)
	require.NoError(t, err)
	assert.Equal(t, 3, dry.Rows)
	assert.Equal(t, 3, dry.Added)
	assert.Empty(t, repo.trades, "a dry run writes nothing")
	assert.Equal(t, 1, syms.calls["HPG"], "one lookup per distinct symbol")

	res, err := svc.Import(ctx, "u", []byte(file), false)
	require.NoError(t, err)
	assert.Equal(t, 3, res.Added)
	assert.Len(t, repo.trades, 3)

	// Same file again: nothing is added. A file with 3 equal rows when 2 exist adds 1.
	res, err = svc.Import(ctx, "u", []byte(file), false)
	require.NoError(t, err)
	assert.Equal(t, 0, res.Added)
	assert.Equal(t, 3, res.Duplicates)
	assert.Len(t, repo.trades, 3)

	three := csvHead + strings.Repeat("2026-03-02,HPG,buy,25000,100\n", 3)
	res, err = svc.Import(ctx, "u", []byte(three), false)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Added)
	assert.Equal(t, 2, res.Duplicates)
	assert.Len(t, repo.trades, 4)
}

func TestImportIsAllOrNothing(t *testing.T) {
	svc, repo, _ := newImportSvc(100)
	ctx := context.Background()
	file := csvHead + "2026-03-02,HPG,buy,25000,100\n2026-03-03,XXX,buy,25000,1\n2026-13-03,HPG,buy,25000,1\n2026-03-04,HPG,buy,47.6,1\n"
	_, err := svc.Import(ctx, "u", []byte(file), false)
	var bad *domain.ImportInvalid
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, 3, bad.Count)
	assert.Equal(t, []domain.RowError{{Line: 3, Code: "unknown_symbol"}, {Line: 4, Code: "invalid_date"}, {Line: 5, Code: "invalid_price"}}, bad.Rows)
	assert.Empty(t, repo.trades)
}

func TestImportOversellRejectsEverything(t *testing.T) {
	svc, repo, _ := newImportSvc(100)
	file := csvHead + "2026-03-02,HPG,buy,25000,100\n2026-03-05,HPG,sell,26000,150\n2026-03-06,VNM,buy,60000,5\n"
	_, err := svc.Import(context.Background(), "u", []byte(file), false)
	var bad *domain.ImportInvalid
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, []domain.RowError{{Line: 3, Code: "oversell"}}, bad.Rows)
	assert.Empty(t, repo.trades, "the valid rows are not written either")

	// Existing shares count: selling 50 of the 100 already held is fine.
	require.NoError(t, svc.Create0(t, "2026-03-02", 100))
	ok := csvHead + "2026-03-05,HPG,sell,26000,50\n"
	_, err = svc.Import(context.Background(), "u", []byte(ok), false)
	require.NoError(t, err)
}

// Create0 buys qty HPG shares through the normal Create path.
func (s *Service) Create0(t *testing.T, date string, qty int64) error {
	d, _ := time.Parse("2006-01-02", date)
	_, err := s.Create(context.Background(), "u", domain.Trade{Symbol: "HPG", Side: domain.Buy, Date: d, Price: 25000, Quantity: qty})
	return err
}

func TestImportLimitsAndFileErrors(t *testing.T) {
	svc, repo, _ := newImportSvc(2)
	ctx := context.Background()
	three := csvHead + "2026-03-02,HPG,buy,25000,1\n2026-03-03,HPG,buy,25000,2\n2026-03-04,HPG,buy,25000,3\n"
	_, err := svc.Import(ctx, "u", []byte(three), false)
	assert.ErrorIs(t, err, domain.ErrTooManyTrades)
	assert.Empty(t, repo.trades)

	_, err = svc.Import(ctx, "u", []byte("a,b\n1,2\n"), false)
	assert.ErrorIs(t, err, domain.ErrImportHeader)
	_, err = svc.Import(ctx, "u", []byte("\xff\xfe"), false)
	assert.ErrorIs(t, err, domain.ErrImportUnreadable)
}

func TestImportListsAtMost50Rows(t *testing.T) {
	svc, _, _ := newImportSvc(1000)
	file := csvHead + strings.Repeat("nope,HPG,buy,25000,1\n", 80)
	_, err := svc.Import(context.Background(), "u", []byte(file), true)
	var bad *domain.ImportInvalid
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, 80, bad.Count)
	assert.Len(t, bad.Rows, 50)
}

func TestExportThenImportAddsNothing(t *testing.T) {
	svc, repo, _ := newImportSvc(100)
	ctx := context.Background()
	d := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	sl := int64(22000)
	for _, tr := range []domain.Trade{
		{Symbol: "HPG", Side: domain.Buy, Date: d, Price: 25000, Quantity: 100, Fee: 10, StopLoss: &sl, Emotion: "calm",
			Tags: []string{"swing"}, Reason: "line\n\"two\", ;x", Review: "=SUM(A1)"},
		{Symbol: "HPG", Side: domain.Sell, Date: d.AddDate(0, 0, 3), Price: 26000, Quantity: 40, Tax: 5, Review: "@r"},
	} {
		_, err := svc.Create(ctx, "u", tr)
		require.NoError(t, err)
	}
	trades, err := svc.Export(ctx, "u")
	require.NoError(t, err)
	for _, comma := range []rune{';', ','} {
		var b strings.Builder
		require.NoError(t, domain.WriteCSV(&b, trades, comma))
		res, err := svc.Import(ctx, "u", []byte(b.String()), false)
		require.NoError(t, err)
		assert.Equal(t, 0, res.Added)
		assert.Equal(t, 2, res.Duplicates)
	}
	assert.Len(t, repo.trades, 2)
}
