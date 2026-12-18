package domain

import "strings"

// Verdict is the conclusion of an admin reading. The product is used by its owner only, so the
// admin may ask for a buy / not-yet conclusion (BUSINESS.md section 4). It must rest on evidence from
// the facts; without that it is VerdictInsufficient. Other users never get one.
type Verdict string

const (
	VerdictBuy          Verdict = "buy"
	VerdictNotYet       Verdict = "not_yet"
	VerdictInsufficient Verdict = "insufficient"
)

// VerdictLabels are the exact first lines of the conclusion section, by locale.
var VerdictLabels = map[string]map[Verdict]string{
	"vi": {VerdictBuy: "Nên mua", VerdictNotYet: "Chưa nên mua", VerdictInsufficient: "Không đủ dữ liệu để kết luận"},
	"en": {VerdictBuy: "Buy", VerdictNotYet: "Not yet", VerdictInsufficient: "Not enough data to conclude"},
}

// MinEvidence is how many distinct numbers from the facts a buy or not-yet conclusion must cite.
const MinEvidence = 2

func normLine(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimLeft(s, "#*-• ")
	s = strings.TrimRight(s, "*:： .")
	return strings.ToLower(strings.TrimSpace(s))
}

// SplitConclusion finds the line that is exactly the conclusion heading (as models write it: with
// "#", "**" or a colon) and returns the text before it and the body after it.
func SplitConclusion(text, heading string) (before, body string, ok bool) {
	lines := strings.Split(text, "\n")
	want := normLine(heading)
	for i := len(lines) - 1; i >= 0; i-- {
		if normLine(lines[i]) == want {
			return strings.Join(lines[:i], "\n"), strings.Join(lines[i+1:], "\n"), true
		}
	}
	return text, "", false
}

// ParseVerdict reads the verdict from the first non-empty line of the conclusion body.
func ParseVerdict(body, locale string) (Verdict, bool) {
	for _, l := range strings.Split(body, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		first := normLine(l)
		// Longest label first: "chưa nên mua" contains "nên mua".
		for _, v := range []Verdict{VerdictInsufficient, VerdictNotYet, VerdictBuy} {
			if label := strings.ToLower(VerdictLabels[locale][v]); first == label || strings.HasPrefix(first, label+":") || strings.HasPrefix(first, label+".") {
				return v, true
			}
		}
		return "", false
	}
	return "", false
}
