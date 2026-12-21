// Package csvx holds the CSV cell rules shared by the features that import and export CSV files
// (journal, market company profiles): delimiter detection, whole-number parsing and formula escaping.
package csvx

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
)

// BOM is the UTF-8 byte order mark that Excel needs to read accents.
const BOM = "\xEF\xBB\xBF"

// StripBOM removes a leading byte order mark.
func StripBOM(data []byte) []byte { return bytes.TrimPrefix(data, []byte(BOM)) }

// formulaStart: a spreadsheet may run a cell that starts with one of these.
const formulaStart = "=+-@\t\r"

// needsQuote tells whether a text cell would be read as a formula (also after earlier apostrophes, so
// that an apostrophe we add can always be told apart from one the user typed).
func needsQuote(s string) bool {
	s = strings.TrimLeft(s, "'")
	return s != "" && strings.IndexByte(formulaStart, s[0]) >= 0
}

// EscapeText prefixes a text cell that looks like a formula with an apostrophe.
func EscapeText(s string) string {
	if needsQuote(s) {
		return "'" + s
	}
	return s
}

// UnescapeText undoes EscapeText.
func UnescapeText(s string) string {
	if strings.HasPrefix(s, "'") && needsQuote(s) {
		return s[1:]
	}
	return s
}

// DetectDelimiter picks ; , or tab by what the header line uses most (ties prefer ; then ,).
func DetectDelimiter(data []byte) rune {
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

// ParseAmount reads a whole number, with thousands groups of exactly 3 digits if any: 47600, 47.600,
// 47,600, 47 600. Anything else (47.6, 1.2345, -5) is an error; there is no guessing.
func ParseAmount(s string) (int64, bool) {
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
