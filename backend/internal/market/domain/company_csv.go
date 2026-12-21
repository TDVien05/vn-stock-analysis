package domain

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"stock-analysis/backend/internal/platform/csvx"
)

// Company CSV header, per column: Vietnamese first, English accepted too.
var companyHeaderVI = []string{"Mã", "Ngành", "Số cổ phiếu lưu hành", "Ban lãnh đạo", "Cổ đông lớn"}
var companyHeaderEN = []string{"symbol", "sector", "shares_outstanding", "leaders", "shareholders"}

// CompanyTemplate is the header-only file an admin fills in: BOM, ';' for vi (Excel with Vietnamese
// regional settings), ',' for anything else.
func CompanyTemplate(locale string) []byte {
	header, comma := companyHeaderEN, ','
	if locale == "vi" {
		header, comma = companyHeaderVI, ';'
	}
	var b bytes.Buffer
	b.WriteString(csvx.BOM)
	w := csv.NewWriter(&b)
	w.Comma = comma
	_ = w.Write(header) // a bytes.Buffer never fails
	w.Flush()
	return b.Bytes()
}

func headerKey(s string) string { return strings.ToLower(strings.TrimSpace(norm.NFC.String(s))) }

func headerOK(rec []string) bool {
	for len(rec) > len(companyHeaderVI) && strings.TrimSpace(rec[len(rec)-1]) == "" {
		rec = rec[:len(rec)-1] // Excel keeps empty columns that were once touched
	}
	if len(rec) != len(companyHeaderVI) {
		return false
	}
	for i, h := range rec {
		k := headerKey(h)
		if k != headerKey(companyHeaderVI[i]) && k != companyHeaderEN[i] {
			return false
		}
	}
	return true
}

var percentRe = regexp.MustCompile(`^[0-9]+([.,][0-9]+)?$`)

// ParseCompanyCSV reads an import file. A file-level problem returns ErrImportHeader, ErrImportUnreadable
// or ErrImportTooManyRows. Otherwise every data row is parsed and checked; bad rows come back as
// CompanyRowError in file order and good ones as CompanyRow. Whether the symbol is listed is for the caller.
func ParseCompanyCSV(data []byte) ([]CompanyRow, []CompanyRowError, error) {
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
	if !headerOK(header) {
		return nil, nil, ErrImportHeader
	}
	var rows []CompanyRow
	var bad []CompanyRowError
	seen := map[string]bool{}
	n := 0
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
		if n++; n > MaxCompanyRows {
			return nil, nil, ErrImportTooManyRows
		}
		c, code := parseCompanyRow(rec)
		if code == "" && seen[c.Symbol] {
			code = "duplicate_symbol"
		}
		if code != "" {
			bad = append(bad, CompanyRowError{Line: line, Code: code})
			continue
		}
		seen[c.Symbol] = true
		rows = append(rows, CompanyRow{Line: line, Company: c})
	}
}

func parseCompanyRow(rec []string) (Company, string) {
	cell := func(i int) string {
		if i < len(rec) {
			return strings.TrimSpace(norm.NFC.String(csvx.UnescapeText(strings.TrimSpace(rec[i]))))
		}
		return ""
	}
	if len(rec) > len(companyHeaderVI) && strings.TrimSpace(strings.Join(rec[len(companyHeaderVI):], "")) != "" {
		return Company{}, "too_many_columns"
	}
	c := Company{Symbol: strings.ToUpper(cell(0)), Leaders: []Leader{}, Shareholders: []Shareholder{}}
	if !ValidSymbol(c.Symbol) {
		return c, "invalid_symbol"
	}
	if s := cell(1); s != "" {
		if utf8.RuneCountInString(s) > MaxSectorRunes {
			return c, "invalid_sector"
		}
		c.Sector = &s
	}
	if s := cell(2); s != "" {
		v, ok := csvx.ParseAmount(s)
		if !ok || v <= 0 {
			return c, "invalid_shares"
		}
		c.SharesOutstanding = &v
	}
	var ok bool
	if c.Leaders, ok = parseLeaders(cell(3)); !ok {
		return c, "invalid_leaders"
	}
	if c.Shareholders, ok = parseShareholders(cell(4)); !ok {
		return c, "invalid_shareholders"
	}
	if c.Sector == nil && c.SharesOutstanding == nil && len(c.Leaders) == 0 && len(c.Shareholders) == 0 {
		return c, "empty_row"
	}
	return c, ""
}

// parts splits a list cell on ';' or a line break (Alt+Enter in Excel) and drops empty parts.
func parts(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '\n' || r == '\r' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseLeaders reads "Name - Position; Name - Position", splitting each on its first " - " (a person may hold two positions).
func parseLeaders(s string) ([]Leader, bool) {
	out := []Leader{}
	for _, p := range parts(s) {
		i := strings.Index(p, " - ")
		if i < 0 {
			return nil, false
		}
		l := Leader{Name: strings.TrimSpace(p[:i]), Position: strings.TrimSpace(p[i+3:])}
		if l.Name == "" || l.Position == "" || utf8.RuneCountInString(l.Name) > MaxPersonRunes ||
			utf8.RuneCountInString(l.Position) > MaxPositionRunes {
			return nil, false
		}
		out = append(out, l)
	}
	return out, len(out) <= MaxListedPeople
}

// parseShareholders reads "Name: 12,5%; Name: 5", splitting each on its last ':'.
func parseShareholders(s string) ([]Shareholder, bool) {
	out := []Shareholder{}
	total := 0.0
	for _, p := range parts(s) {
		i := strings.LastIndex(p, ":")
		if i < 0 {
			return nil, false
		}
		name := strings.TrimSpace(p[:i])
		num := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(p[i+1:]), "%"))
		if name == "" || utf8.RuneCountInString(name) > MaxPersonRunes || !percentRe.MatchString(num) {
			return nil, false
		}
		v, err := strconv.ParseFloat(strings.Replace(num, ",", ".", 1), 64)
		if err != nil || v <= 0 || v > 100 {
			return nil, false
		}
		total += v
		out = append(out, Shareholder{Name: name, Percent: v})
	}
	return out, len(out) <= MaxListedPeople && total <= MaxShareholderSum+1e-9
}
