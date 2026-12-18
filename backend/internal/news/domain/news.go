// Package domain holds the news feature's entities and rules: recent articles about a listed symbol
// found on the web (TinySearch), and an AI summary of them. No outside library, no adapter.
package domain

import (
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	ErrInvalidSymbol    = errors.New("invalid symbol")
	ErrUnknownSymbol    = errors.New("symbol is not listed")
	ErrCatalogDown      = errors.New("symbol listing unavailable")
	ErrNotConfigured    = errors.New("news search is not configured")
	ErrQuota            = errors.New("news search quota used up")
	ErrBusy             = errors.New("news search budget for this minute used up")
	ErrSourceFailed     = errors.New("news search failed")
	ErrNoNews           = errors.New("no recent news for this symbol")
	ErrLLMNotConfigured = errors.New("llm not configured")
	ErrLLMFailed        = errors.New("llm failed")
	ErrAdvice           = errors.New("answer gave investment advice")
)

var symbolRE = regexp.MustCompile(`^[A-Z0-9]{1,20}$`)

// NormalizeSymbol upper-cases and checks a symbol.
func NormalizeSymbol(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !symbolRE.MatchString(s) {
		return "", ErrInvalidSymbol
	}
	return s, nil
}

// NormalizeLocale returns "en" or the default "vi".
func NormalizeLocale(l string) string {
	if l == "en" {
		return "en"
	}
	return "vi"
}

// Article is one search hit. Content (the page text) is never part of it: it only feeds the summary
// and stays inside the backend, because the articles belong to their publishers.
type Article struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	Source  string `json:"source"`
	// PublishedAt is set when the search gave a machine date; DateText keeps a relative one
	// ("2 giờ trước") that cannot be placed on a calendar.
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	DateText    string     `json:"dateText,omitempty"`
}

// Digest is the article list of a symbol at one moment.
type Digest struct {
	Symbol    string    `json:"symbol"`
	Articles  []Article `json:"articles"`
	FetchedAt time.Time `json:"fetchedAt"`
}

// Summary is the AI summary of a digest's top articles.
type Summary struct {
	Symbol      string
	Locale      string
	Text        string
	Model       string
	GeneratedAt time.Time
	// Sources are the articles the model read, numbered [1], [2]... in the text.
	Sources []Article
}

const maxSnippet = 400

var (
	mdLink    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdHeading = regexp.MustCompile(`(?m)^\s*#{1,6}\s*`)
	spaces    = regexp.MustCompile(`\s+`)
)

// CleanText turns a snippet or title that may carry Markdown into one plain line, capped.
func CleanText(s string, max int) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdHeading.ReplaceAllString(s, "")
	s = strings.NewReplacer("**", "", "__", "", "`", "").Replace(s)
	s = strings.TrimSpace(spaces.ReplaceAllString(s, " "))
	if r := []rune(s); max > 0 && len(r) > max {
		s = strings.TrimSpace(string(r[:max])) + "…"
	}
	return s
}

// ParseDate reads a search date. Only RFC 3339 is trusted; anything else ("18 thg 11, 2026",
// "2 giờ trước") is kept as text.
func ParseDate(s string) (*time.Time, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, ""
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		t = t.UTC()
		return &t, ""
	}
	return nil, CleanText(s, 40)
}

// SafeURL accepts only absolute http(s) links: they end up in an href on the page.
func SafeURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return "", false
	}
	return u.String(), true
}

// Tidy cleans, de-duplicates and orders search hits: dated articles newest first, then the undated
// ones in search order. It keeps at most max.
func Tidy(list []Article, max int) []Article {
	seen := make(map[string]bool, len(list))
	out := make([]Article, 0, len(list))
	for _, a := range list {
		u, ok := SafeURL(a.URL)
		if !ok || seen[u] {
			continue
		}
		seen[u] = true
		a.URL = u
		a.Title = CleanText(a.Title, 200)
		a.Snippet = CleanText(a.Snippet, maxSnippet)
		a.Source = CleanText(a.Source, 80)
		if a.Title == "" {
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := out[i].PublishedAt, out[j].PublishedAt
		switch {
		case pi != nil && pj != nil:
			return pi.After(*pj)
		case pi != nil:
			return true
		default:
			return false
		}
	})
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}

// PickForSummary takes the first n articles of a tidied list, dated ones first (Tidy already put them
// there). Undated hits are often listing or tag pages, so they only fill in when there are too few.
func PickForSummary(list []Article, n int) []Article {
	if n <= 0 || len(list) <= n {
		return list
	}
	return list[:n]
}

// ArticleBody drops the site menu a fetched page starts with: Markdown pages from news sites put the
// navigation before the article's "# Title" line. A page without such a heading is kept whole.
func ArticleBody(page string) string {
	if strings.HasPrefix(page, "# ") {
		return page
	}
	if i := strings.Index(page, "\n# "); i >= 0 {
		return page[i+1:]
	}
	return page
}
