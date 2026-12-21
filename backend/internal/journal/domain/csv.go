package domain

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"stock-analysis/backend/internal/platform/csvx"
)

// CSVHeader is the fixed header row of an export; an import reads columns by these names.
var CSVHeader = []string{"date", "symbol", "side", "price", "quantity", "fee", "tax", "take_profit", "stop_loss",
	"emotion", "tags", "reason", "review"}

var requiredColumns = []string{"date", "symbol", "side", "price", "quantity"}

var (
	ErrImportHeader     = errors.New("csv header lacks a required column")
	ErrImportUnreadable = errors.New("file is not readable UTF-8 CSV")
)

// RowError is one rejected CSV row; Line is the line in the file where the row starts.
type RowError struct {
	Line int
	Code string
}

// ImportInvalid means rows were rejected, so nothing was written. Rows is cut to the first few.
type ImportInvalid struct {
	Rows  []RowError
	Count int
}

func (e *ImportInvalid) Error() string { return fmt.Sprintf("%d rows rejected", e.Count) }

// ImportRow is a parsed, normalized and rule-checked trade with its line in the file.
type ImportRow struct {
	Line  int
	Trade Trade
}

// Fingerprint is every field of the trade except its id and timestamps. Two trades with the same
// fingerprint are the same row for the duplicate check of an import.
func (t Trade) Fingerprint() string {
	plan := func(p *int64) string {
		if p == nil {
			return "-"
		}
		return strconv.FormatInt(*p, 10)
	}
	return fmt.Sprintf("%s|%s|%s|%d|%d|%d|%d|%s|%s|%s|%q|%q|%q", t.Date.Format("2006-01-02"), t.Symbol, t.Side, t.Price,
		t.Quantity, t.Fee, t.Tax, plan(t.TakeProfit), plan(t.StopLoss), t.Emotion, t.Tags, t.Reason, t.Review)
}

// WriteCSV writes the trades (in the order given) with a UTF-8 byte order mark, so Excel reads accents.
// Text cells that look like formulas get a leading apostrophe.
func WriteCSV(w io.Writer, trades []Trade, comma rune) error {
	if _, err := w.Write([]byte(csvx.BOM)); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.Comma = comma
	if err := cw.Write(CSVHeader); err != nil {
		return err
	}
	plan := func(p *int64) string {
		if p == nil {
			return ""
		}
		return strconv.FormatInt(*p, 10)
	}
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	for _, t := range trades {
		err := cw.Write([]string{t.Date.Format("2006-01-02"), t.Symbol, t.Side, n(t.Price), n(t.Quantity), n(t.Fee), n(t.Tax),
			plan(t.TakeProfit), plan(t.StopLoss), t.Emotion, csvx.EscapeText(strings.Join(t.Tags, ", ")), csvx.EscapeText(t.Reason),
			csvx.EscapeText(t.Review)})
		if err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

var (
	isoDate = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})$`)
	vnDate  = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)
)

// parseDate reads YYYY-MM-DD or DD/MM/YYYY (day and month may have one digit) and refuses 31/02.
func parseDate(s string) (time.Time, bool) {
	var y, m, d string
	if g := isoDate.FindStringSubmatch(s); g != nil {
		y, m, d = g[1], g[2], g[3]
	} else if g := vnDate.FindStringSubmatch(s); g != nil {
		d, m, y = g[1], g[2], g[3]
	} else {
		return time.Time{}, false
	}
	yi, _ := strconv.Atoi(y)
	mi, _ := strconv.Atoi(m)
	di, _ := strconv.Atoi(d)
	t := time.Date(yi, time.Month(mi), di, 0, 0, 0, 0, time.UTC)
	if t.Year() != yi || int(t.Month()) != mi || t.Day() != di {
		return time.Time{}, false
	}
	return t, true
}

// ParseCSV reads an import file. A file-level problem returns ErrImportHeader or ErrImportUnreadable.
// Otherwise every data row is parsed, normalized and checked with the rules of Create (except that the
// symbol must also be listed, which the caller checks); rows that fail are returned as RowError, in
// file order, and the good rows as ImportRow.
func ParseCSV(data []byte, today time.Time) ([]ImportRow, []RowError, error) {
	data = csvx.StripBOM(data)
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, nil, ErrImportUnreadable
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = csvx.DetectDelimiter(data)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, ErrImportUnreadable // empty file or broken quoting
	}
	col := map[string]int{}
	for i, h := range header {
		name := strings.ToLower(strings.TrimSpace(h))
		if _, dup := col[name]; dup && name != "" {
			return nil, nil, ErrImportHeader
		}
		col[name] = i
	}
	for _, name := range requiredColumns {
		if _, ok := col[name]; !ok {
			return nil, nil, ErrImportHeader
		}
	}

	var rows []ImportRow
	var bad []RowError
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return rows, bad, nil
		}
		if err != nil {
			return nil, nil, ErrImportUnreadable
		}
		line, _ := r.FieldPos(0)
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			continue
		}
		get := func(name string) string {
			if i, ok := col[name]; ok && i < len(rec) {
				return rec[i]
			}
			return ""
		}
		t, code := parseRow(get, today)
		if code != "" {
			bad = append(bad, RowError{Line: line, Code: code})
			continue
		}
		rows = append(rows, ImportRow{Line: line, Trade: t})
	}
}

func parseRow(get func(string) string, today time.Time) (Trade, string) {
	var t Trade
	var ok bool
	if t.Date, ok = parseDate(strings.TrimSpace(get("date"))); !ok {
		return t, "invalid_date"
	}
	switch strings.ToLower(strings.TrimSpace(get("side"))) {
	case "buy", "mua":
		t.Side = Buy
	case "sell", "bán":
		t.Side = Sell
	default:
		return t, "invalid_side"
	}
	if t.Price, ok = csvx.ParseAmount(get("price")); !ok {
		return t, "invalid_price"
	}
	if t.Quantity, ok = csvx.ParseAmount(get("quantity")); !ok {
		return t, "invalid_quantity"
	}
	for _, f := range []struct {
		name string
		to   *int64
	}{{"fee", &t.Fee}, {"tax", &t.Tax}} {
		if v := strings.TrimSpace(get(f.name)); v != "" {
			if *f.to, ok = csvx.ParseAmount(v); !ok {
				return t, "invalid_number"
			}
		}
	}
	for _, f := range []struct {
		name string
		to   **int64
	}{{"take_profit", &t.TakeProfit}, {"stop_loss", &t.StopLoss}} {
		if v := strings.TrimSpace(get(f.name)); v != "" {
			n, ok := csvx.ParseAmount(v)
			if !ok {
				return t, "invalid_number"
			}
			*f.to = &n
		}
	}
	t.Symbol = get("symbol")
	t.Emotion = strings.ToLower(strings.TrimSpace(get("emotion")))
	t.Reason, t.Review = csvx.UnescapeText(get("reason")), csvx.UnescapeText(get("review"))
	if tags := csvx.UnescapeText(get("tags")); strings.TrimSpace(tags) != "" {
		t.Tags = strings.Split(tags, ",")
	}
	t.Normalize()
	return t, t.Problem(today)
}
