package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Style is how the user says they invest. It only decides which criteria the reading stresses;
// it is never turned into a recommendation.
type Style string

const (
	StyleLongTerm Style = "long_term" // hold for years: the long price trend
	StyleCyclical Style = "cyclical"  // ride a price cycle over months to quarters
	StyleSwing    Style = "swing"     // trade swings over days to weeks: trend, momentum, liquidity
)

// Styles is every accepted style, in display order.
var Styles = []Style{StyleLongTerm, StyleCyclical, StyleSwing}

// ParseStyle accepts only the fixed values: the style goes into the prompt, so free text never does.
func ParseStyle(s string) (Style, error) {
	for _, st := range Styles {
		if string(st) == s {
			return st, nil
		}
	}
	return "", ErrInvalidStyle
}

// Request is one reading the user asks for.
type Request struct {
	Symbol string
	Style  Style
	Margin bool // the user says they would use margin (borrowed money)
	Locale string
	// UserID is the signed-in caller; the reading is held for them so they can save it.
	UserID string
	// Verdict asks for a buy / not-yet conclusion backed by evidence. Only the admin gets it.
	Verdict bool
}

var (
	ErrInvalidSymbol    = errors.New("insight: invalid symbol")
	ErrInvalidStyle     = errors.New("insight: invalid style")
	ErrInvalidQuestion  = errors.New("insight: the question must be 1 to 500 characters")
	ErrNoData           = errors.New("insight: no price history")
	ErrLLMNotConfigured = errors.New("insight: llm is not configured")
	ErrLLMFailed        = errors.New("insight: llm request failed")
	// ErrAdvice means the model kept giving buy/sell advice despite the rules; nothing is shown.
	ErrAdvice = errors.New("insight: answer contained investment advice")
	// ErrUnverified means every part of the answer used numbers the facts do not support; nothing is left to show.
	ErrUnverified = errors.New("insight: no part of the answer could be checked against the data")
)

var symbolRe = regexp.MustCompile(`^[A-Z0-9]{1,12}$`)

// NormalizeSymbol upper-cases and checks a ticker.
func NormalizeSymbol(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !symbolRe.MatchString(s) {
		return "", ErrInvalidSymbol
	}
	return s, nil
}

// Question is one free-text question about a symbol.
type Question struct {
	Symbol string
	Text   string
	Locale string
}

// MaxQuestionRunes bounds the question: it goes into the prompt, so it stays short.
const MaxQuestionRunes = 500

// NormalizeQuestion strips control characters (newline and tab stay), trims, and checks the length.
func NormalizeQuestion(s string) (string, error) {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s))
	if n := utf8.RuneCountInString(s); n < 1 || n > MaxQuestionRunes {
		return "", ErrInvalidQuestion
	}
	return s, nil
}
