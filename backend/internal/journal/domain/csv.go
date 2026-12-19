package domain

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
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

// formulaStart: a spreadsheet may run a cell that starts with one of these.
const formulaStart = "=+-@\t\r"

// needsQuote tells whether a text cell would be read as a formula (also after earlier apostrophes, so
// that an apostrophe we add can always be told apart from one the user typed).
func needsQuote(s string) bool {
	s = strings.TrimLeft(s, "'")
	return s != "" && strings.IndexByte(formulaStart, s[0]) >= 0
}

func escapeText(s string) string {
	if needsQuote(s) {
		return "'" + s
	}
	return s
}

func unescapeText(s string) string {
	if strings.HasPrefix(s, "'") && needsQuote(s) {
		return s[1:]
	}
	return s
}

// WriteCSV writes the trades (in the order given) with a UTF-8 byte order mark, so Excel reads accents.
// Text cells that look like formulas get a leading apostrophe.
func WriteCSV(w io.Writer, trades []Trade, comma rune) error {
	if _, err := w.Write([]byte("\xEF\xBB\xBF")); err != nil {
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
			plan(t.TakeProfit), plan(t.StopLoss), t.Emotion, escapeText(strings.Join(t.Tags, ", ")), escapeText(t.Reason),
			escapeText(t.Review)})
		if err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// detectDelimiter picks ; , or tab by what the header line uses most (ties prefer ; then ,).
func detectDelimiter(data []byte) rune {
	var line []byte
	for _, l := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			line = l
			break
		}
	}
	best, bestN := ',', 0
	for _, c := range []rune{';', ',', '\t'} {
		if n := bytes.Count(line, []byte(string(c))); n > bestN {
			best, bestN = c, n
		}
	}
	return best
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

// parseAmount reads a whole number, with thousands groups of exactly 3 digits if any: 47600, 47.600,
// 47,600, 47 600. Anything else (47.6, 1.2345, -5) is an error; there is no guessing.
func parseAmount(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	sep := ""
	for _, c := range s {
		if c < '0' || c > '9' {
			sep = string(c)
			break
		}
	}
	if sep != "" {
		if !slices.Contains([]string{".", ",", " ", "\u00a0", "\u202f"}, sep) {
			return 0, false
		}
		parts := strings.Split(s, sep)
		for i, p := range parts {
			switch {
			case p == "", strings.Trim(p, "0123456789") != "":
				return 0, false
			case i == 0 && (len(p) > 3 || p[0] == '0'), i > 0 && len(p) != 3:
				return 0, false
			}
		}
		s = strings.Join(parts, "")
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

// ParseCSV reads an import file. A file-level problem returns ErrImportHeader or ErrImportUnreadable.
// Otherwise every data row is parsed, normalized and checked with the rules of Create (except that the
// symbol must also be listed, which the caller checks); rows that fail are returned as RowError, in
// file order, and the good rows as ImportRow.
func ParseCSV(data []byte, today time.Time) ([]ImportRow, []RowError, error) {
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, nil, ErrImportUnreadable
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = detectDelimiter(data)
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
	if t.Price, ok = parseAmount(get("price")); !ok {
		return t, "invalid_price"
	}
	if t.Quantity, ok = parseAmount(get("quantity")); !ok {
		return t, "invalid_quantity"
	}
	for _, f := range []struct {
		name string
		to   *int64
	}{{"fee", &t.Fee}, {"tax", &t.Tax}} {
		if v := strings.TrimSpace(get(f.name)); v != "" {
			if *f.to, ok = parseAmount(v); !ok {
				return t, "invalid_number"
			}
		}
	}
	for _, f := range []struct {
		name string
		to   **int64
	}{{"take_profit", &t.TakeProfit}, {"stop_loss", &t.StopLoss}} {
		if v := strings.TrimSpace(get(f.name)); v != "" {
			n, ok := parseAmount(v)
			if !ok {
				return t, "invalid_number"
			}
			*f.to = &n
		}
	}
	t.Symbol = get("symbol")
	t.Emotion = strings.ToLower(strings.TrimSpace(get("emotion")))
	t.Reason, t.Review = unescapeText(get("reason")), unescapeText(get("review"))
	if tags := unescapeText(get("tags")); strings.TrimSpace(tags) != "" {
		t.Tags = strings.Split(tags, ",")
	}
	t.Normalize()
	return t, t.Problem(today)
}
