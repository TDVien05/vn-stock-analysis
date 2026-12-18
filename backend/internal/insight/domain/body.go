package domain

import (
	"regexp"
	"slices"
	"strings"
)

var (
	sentenceEnd = regexp.MustCompile(`[.!?]\s+`)
	numberedRe  = regexp.MustCompile(`^\d+[.)]\s`)
	labelRe     = regexp.MustCompile(`^[^\s.:!?][^.:!?]{0,50}:\s`)
	blankRuns   = regexp.MustCompile(`\n{3,}`)
)

// CheckBody judges every number of a reading (the same reader as CheckEvidence, a little more lenient: see
// reader.body) and removes what it cannot support. A bullet, numbered or "Label: ..." line holding a bad
// number is dropped whole; in a plain paragraph only the sentences holding one are. Lines that are exactly
// a heading are kept. A section left with nothing after a drop gets note. clean is text unchanged when
// nothing is bad; bad lists the unsupported numbers and dropped counts the lines and sentences removed.
func CheckBody(text string, headings []string, t *Technical, note string) (clean string, bad []string, dropped int) {
	facts := evidenceFacts(t)
	isHeading := headingMatcher(headings)
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	heading, kept, cut := -1, false, false // the open section: its heading in out, any line kept, any line dropped
	closeSection := func() {
		if heading >= 0 && cut && !kept {
			out = slices.Insert(out, heading+1, note)
		}
	}
	seen := map[string]bool{}
	for _, line := range lines {
		switch {
		case isHeading(line):
			closeSection()
			out = append(out, line)
			heading, kept, cut = len(out)-1, false, false
		case strings.TrimSpace(line) == "":
			out = append(out, line)
		default:
			res, nums, parts := checkBodyLine(line, t.Bars, facts)
			for _, n := range nums {
				if !seen[n] {
					seen[n] = true
					bad = append(bad, n)
				}
			}
			dropped += parts
			cut = cut || parts > 0
			if res != "" {
				out = append(out, res)
				kept = true
			}
		}
	}
	closeSection()
	if dropped == 0 {
		return text, nil, 0
	}
	clean = strings.TrimSpace(blankRuns.ReplaceAllString(strings.Join(out, "\n"), "\n\n"))
	return clean, bad, dropped
}

func headingMatcher(headings []string) func(string) bool {
	return func(l string) bool {
		return strings.TrimSpace(l) != "" && slices.ContainsFunc(headings, func(h string) bool { return normLine(h) == normLine(l) })
	}
}

// NumberStats counts the numbers CheckBody judges in text (every occurrence, not distinct ones) and how
// many of them it finds unsupported. It changes nothing.
func NumberStats(text string, headings []string, t *Technical) (checked, unsupported int) {
	facts, isHeading := evidenceFacts(t), headingMatcher(headings)
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || isHeading(line) {
			continue
		}
		j := judgeBodyLine(line, t.Bars, facts)
		checked += len(j.r.nums)
		unsupported += len(j.nums)
	}
	return checked, unsupported
}

// bodyLine is one line read and judged: at holds the positions (in the whole line) of the unsupported
// numbers and nums their text.
type bodyLine struct {
	r                 *reader
	text, low, prefix string
	at                []int
	nums              []string
}

func judgeBodyLine(line string, bars int, facts []evFact) bodyLine {
	text := strings.TrimSpace(line)
	low := strings.ToLower(text)
	prefix := bulletRe.FindString(low)
	j := bodyLine{r: newReader(low[len(prefix):], bars, facts, true), text: text, low: low, prefix: prefix}
	for _, n := range j.r.nums {
		if j.r.judge(n) == bad {
			j.at, j.nums = append(j.at, len(prefix)+n.start), append(j.nums, n.text)
		}
	}
	return j
}

// checkBodyLine returns the line without its unsupported parts ("" when nothing is left), the unsupported
// numbers and how many parts were removed. The whole line is read for context; a number is mapped back to
// its sentence by position.
func checkBodyLine(line string, bars int, facts []evFact) (kept string, nums []string, parts int) {
	j := judgeBodyLine(line, bars, facts)
	text, low, prefix, at, nums := j.text, j.low, j.prefix, j.at, j.nums
	if len(at) == 0 {
		return line, nil, 0
	}
	// Positions are only comparable when lower-casing kept every byte length.
	if len(low) != len(text) || prefix != "" || numberedRe.MatchString(text) || labelRe.MatchString(strings.TrimLeft(text, "*# ")) {
		return "", nums, 1
	}
	var keep []string
	start := 0
	for _, m := range append(sentenceEnd.FindAllStringIndex(text, -1), []int{len(text), len(text)}) {
		if start >= len(text) {
			break
		}
		end := m[1]
		if slices.ContainsFunc(at, func(p int) bool { return p >= start && p < end }) {
			parts++
		} else {
			keep = append(keep, text[start:end])
		}
		start = end
	}
	return strings.TrimSpace(strings.Join(keep, "")), nums, parts
}
