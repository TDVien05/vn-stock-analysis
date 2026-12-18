package domain

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Fact is one indicator as the model sees it: its JSON name, its value (nil when it could not be
// computed) and the decimals it is rounded to.
type Fact struct {
	Name     string
	Value    *float64
	Decimals int
}

// Facts is the single list of indicators shared by the model input, MissingIndicators and CheckEvidence.
func Facts(t *Technical) []Fact {
	last := t.LastClose
	return []Fact{
		{"lastClose", &last, 2},
		{"sma20", t.SMA20, 2}, {"sma50", t.SMA50, 2}, {"sma200", t.SMA200, 2},
		{"closeVsSma20Pct", t.VsSMA20, 1}, {"closeVsSma50Pct", t.VsSMA50, 1}, {"closeVsSma200Pct", t.VsSMA200, 1},
		{"rsi14", t.RSI14, 1}, {"macd", t.MACD, 3}, {"macdSignal", t.MACDSignal, 3}, {"macdHistogram", t.MACDHistogram, 3},
		{"atr14PctOfPrice", t.ATR14Pct, 2}, {"adx14", t.ADX14, 1}, {"plusDi14", t.PlusDI, 1}, {"minusDi14", t.MinusDI, 1},
		{"bollingerUpper", t.BBUpper, 2}, {"bollingerLower", t.BBLower, 2}, {"bollingerWidthPct", t.BBWidthPct, 1},
		{"bollingerWidthRankIn120BarsPct", t.BBWidthRank120, 0}, {"netVolume20BarsPct", t.OBV20Pct, 1},
		{"closeInRange60Pct", t.RangePos60, 0}, {"lastVolumeVsAvg20", t.VolumeRatio20, 2}, {"avgVolume20Shares", t.AvgVolume20, 0},
		{"high20", t.High20, 2}, {"low20", t.Low20, 2}, {"closeVsHigh20Pct", t.VsHigh20, 1}, {"closeVsLow20Pct", t.VsLow20, 1},
		{"high60", t.High60, 2}, {"low60", t.Low60, 2}, {"closeVsHigh60Pct", t.VsHigh60, 1}, {"closeVsLow60Pct", t.VsLow60, 1},
		{"change20BarsPct", t.Change20, 1}, {"change60BarsPct", t.Change60, 1}, {"change120BarsPct", t.Change120, 1},
		{"change250BarsPct", t.Change250, 1},
	}
}

// Round rounds v to the given number of decimals.
func Round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// mentionDef is a word or phrase naming an indicator, and the facts a number after it may be.
// A fact name ending in * is a prefix. Generic mentions (price, movement) are weaker than specific ones.
type mentionDef struct {
	re      *regexp.Regexp
	generic bool
	facts   []string
	thr     []float64 // the app's own thresholds for this indicator: context, never evidence
	thrFact string    // the fact a threshold is compared against
}

func def(pattern string, generic bool, facts ...string) mentionDef {
	return mentionDef{re: regexp.MustCompile(pattern), generic: generic, facts: facts}
}

func withThr(d mentionDef, fact string, thr ...float64) mentionDef {
	d.thr, d.thrFact = thr, fact
	return d
}

var mentionDefs = func() []mentionDef {
	var defs []mentionDef
	for _, n := range []string{"20", "50", "200"} {
		defs = append(defs, def(`(?:sma|ma|đường trung bình)\s*`+n, false, "sma"+n, "closeVsSma"+n+"Pct"))
	}
	return append(defs,
		withThr(def(`rsi\d*`, false, "rsi*"), "rsi14", 30, 50, 70),
		withThr(def(`macd`, false, "macd*"), "macd", 0),
		withThr(def(`histogram`, false, "macd*"), "macdHistogram", 0),
		def(`đường tín hiệu|signal line`, false, "macd*"),
		withThr(def(`adx\d*`, false, "adx*"), "adx14", 20, 25),
		def(`(?:\+|plus\s*)di\d*|di\+`, false, "plusDi*"),
		def(`[-−–]di\d*|di[-−–]`, false, "minusDi*"),
		def(`atr\d*`, false, "atr*"),
		def(`bollinger`, false, "bollinger*"),
		def(`khối lượng|thanh khoản|volume|obv|liquidity`, false, "netVolume*", "lastVolume*", "avgVolume*"),
		def(`đỉnh|cao nhất|high(?:est)?\d*`, false, "high*", "closeVsHigh*", "closeInRange60Pct"),
		def(`đáy|thấp nhất|low(?:est)?\d*`, false, "low*", "closeVsLow*", "closeInRange60Pct"),
		def(`vùng|biên|range\d*|vị trí`, false, "closeInRange60Pct"),
		def(`giá|đóng cửa|price|close`, true, "lastClose", "change*", "closeVs*", "closeInRange60Pct"),
		def(`thay đổi|tăng|giảm|change|rose|fell|up|down|gain|lost`, true, "change*"),
	)
}()

func hasFact(list []string, name string) bool {
	for _, p := range list {
		if p == name || strings.HasSuffix(p, "*") && strings.HasPrefix(name, p[:len(p)-1]) {
			return true
		}
	}
	return false
}

var (
	numberRe  = regexp.MustCompile(`\d{1,3}(?:[.,]\d{3}){2,}|\d+(?:[.,]\d+)?`) // grouped integers first
	windowRe  = regexp.MustCompile(`(\d+)[\s-]*(?:phiên|ngày|bars?|sessions?|days?)`)
	maParamRe = regexp.MustCompile(`(?:sma|ma|đường trung bình)[\s(]*(\d+)`)
	oscParam  = regexp.MustCompile(`(?:rsi|adx|atr|di)[\s(]*(\d+)`)
	fixedRe   = regexp.MustCompile(`macd[\s(]*12\D{1,3}26\D{1,3}9|bollinger[\s(]*20\s*[,/]\s*2|\d{4}-\d{2}-\d{2}|\d{1,2}/\d{1,2}(?:/\d{4})?|^\d+[.)]\s`)
	clauseRe  = regexp.MustCompile(`[,;.]\s|\s(?:và|and|nhưng|but|trong khi|while)\s`)
	factWin   = regexp.MustCompile(`^(?:high|low|closeVsHigh|closeVsLow|change)(\d+)`)
	bulletRe  = regexp.MustCompile(`^[-•*]\s+`)
	negatedRe = regexp.MustCompile(`(?:^|[^\p{L}])(?:không|chưa|not)\s+$`)
	cmpRe     = regexp.MustCompile(`dưới|trên|vượt|ngưỡng|mức|below|above|over|under|threshold`)
	lowerCmp  = regexp.MustCompile(`dưới|below|under`)
	negWords  = regexp.MustCompile(`giảm|thấp hơn|dưới|âm|mất|kém|below|under|down|fell|lower|lost|negative`)
	posWords  = regexp.MustCompile(`tăng|cao hơn|trên|vượt|dương|above|over|up|rose|higher|gain|positive`)
)

// words returns the matches of re that are whole words (not inside a longer word).
func words(re *regexp.Regexp, s string) [][]int {
	var out [][]int
	for _, m := range re.FindAllStringIndex(s, -1) {
		l, _ := utf8.DecodeLastRuneInString(s[:m[0]])
		r, _ := utf8.DecodeRuneInString(s[m[1]:])
		if !unicode.IsLetter(l) && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			out = append(out, m)
		}
	}
	return out
}

// direction is the sign of the last direction word in s (0 when there is none). A word after
// "không", "chưa" or "not" says nothing.
func direction(s string) int {
	best, sign := -1, 0
	for _, d := range []struct {
		re   *regexp.Regexp
		sign int
	}{{negWords, -1}, {posWords, 1}} {
		for _, m := range words(d.re, s) {
			if m[0] >= best && !negatedRe.MatchString(s[:m[0]]) {
				best, sign = m[0], d.sign
			}
		}
	}
	return sign
}

type mention struct {
	start int
	d     *mentionDef
}

type window struct{ val, pos int }

type cited struct {
	text       string
	start, end int
	value      float64
	dec        int
	sign       int // explicit "-" or "+"
	million    bool
}

type evFact struct {
	name string
	v    float64
}

// reader holds one line of a conclusion: its numbers, the indicators it names and its clauses.
type reader struct {
	s        string
	facts    []evFact
	mentions []mention
	windows  []window
	clauses  [][2]int
	nums     []cited
}

func parseNumber(raw string) (v float64, dec int, ok bool) {
	s := raw
	if strings.Count(s, ",")+strings.Count(s, ".") > 1 {
		s = strings.NewReplacer(",", "", ".", "").Replace(s) // 12,092,990
	} else if i := strings.IndexByte(s, ','); i >= 0 {
		if len(s)-i-1 == 3 {
			s = strings.Replace(s, ",", "", 1) // 1,234 is a thousands separator
		} else {
			s = strings.Replace(s, ",", ".", 1) // 12,5 is a decimal comma
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		dec = len(s) - i - 1
	}
	return v, dec, err == nil
}

func newReader(line string, bars int, facts []evFact) *reader {
	r := &reader{s: line, facts: facts}
	var masks [][2]int
	masked := func(a, b int) bool {
		for _, m := range masks {
			if a < m[1] && m[0] < b {
				return true
			}
		}
		return false
	}
	// plainInt: the integer at [a,b) is written without a decimal part or a percent sign.
	plainInt := func(a, b int) bool {
		rest := line[b:]
		return !(strings.HasPrefix(rest, "%") || len(rest) > 1 && (rest[0] == '.' || rest[0] == ',') && rest[1] >= '0' && rest[1] <= '9')
	}
	leftOK := func(a int, digits bool) bool {
		l, _ := utf8.DecodeLastRuneInString(line[:a])
		return !unicode.IsLetter(l) && !(digits && (unicode.IsDigit(l) || l == '.' || l == ','))
	}
	for _, m := range windowRe.FindAllStringSubmatchIndex(line, -1) {
		v, _ := strconv.Atoi(line[m[2]:m[3]])
		next, _ := utf8.DecodeRuneInString(line[m[1]:])
		if (v == 14 || v == 20 || v == 50 || v == 60 || v == 120 || v == 200 || v == 250 || v == bars) && leftOK(m[2], true) && !unicode.IsLetter(next) {
			masks = append(masks, [2]int{m[2], m[3]})
			r.windows = append(r.windows, window{v, m[2]})
		}
	}
	for _, p := range []struct {
		re   *regexp.Regexp
		vals []int
	}{{maParamRe, []int{20, 50, 200}}, {oscParam, []int{14}}} {
		for _, m := range p.re.FindAllStringSubmatchIndex(line, -1) {
			if v, _ := strconv.Atoi(line[m[2]:m[3]]); slices.Contains(p.vals, v) && leftOK(m[0], false) && plainInt(m[2], m[3]) {
				masks = append(masks, [2]int{m[2], m[3]})
			}
		}
	}
	for _, m := range fixedRe.FindAllStringIndex(line, -1) {
		masks = append(masks, [2]int{m[0], m[1]})
	}

	for _, m := range numberRe.FindAllStringIndex(line, -1) {
		before, _ := utf8.DecodeLastRuneInString(line[:m[0]])
		after, _ := utf8.DecodeRuneInString(line[m[1]:])
		if unicode.IsLetter(before) || unicode.IsDigit(before) || unicode.IsLetter(after) || masked(m[0], m[1]) {
			continue
		}
		v, dec, ok := parseNumber(line[m[0]:m[1]])
		if !ok || dec == 0 && v >= 1990 && v <= 2100 { // a year
			continue
		}
		n := cited{text: line[m[0]:m[1]], start: m[0], end: m[1], value: v, dec: dec}
		if c, size := utf8.DecodeLastRuneInString(line[:m[0]]); c == '-' || c == '−' || c == '–' || c == '+' {
			if p, _ := utf8.DecodeLastRuneInString(line[:m[0]-size]); !unicode.IsLetter(p) && !unicode.IsDigit(p) {
				n.sign = 1
				if c != '+' {
					n.sign = -1
				}
			}
		}
		rest := strings.TrimLeft(line[m[1]:], " ")
		n.million = strings.HasPrefix(rest, "triệu") || strings.HasPrefix(rest, "million")
		r.nums = append(r.nums, n)
	}

	for i := range mentionDefs {
		d := &mentionDefs[i]
		for _, m := range words(d.re, line) {
			// "đánh giá" (to assess) is not a price.
			if d.generic && strings.HasSuffix(strings.TrimSpace(line[:m[0]]), "đánh") {
				continue
			}
			r.mentions = append(r.mentions, mention{m[0], d})
		}
	}
	sort.SliceStable(r.mentions, func(i, j int) bool { return r.mentions[i].start < r.mentions[j].start })

	prev := 0
	for _, m := range clauseRe.FindAllStringIndex(line, -1) {
		r.clauses = append(r.clauses, [2]int{prev, m[0]})
		prev = m[1]
	}
	r.clauses = append(r.clauses, [2]int{prev, len(line) + 1})
	return r
}

func (r *reader) clause(pos int) (lo, hi int) {
	for _, c := range r.clauses {
		if pos >= c[0] && pos <= c[1] {
			return c[0], c[1]
		}
	}
	return 0, len(r.s)
}

// windowNear is the window length written nearest to pos: in its clause on either side, else the last one before.
func (r *reader) windowNear(pos, lo, hi int) (val int, ok bool) {
	best := 1 << 30
	for _, w := range r.windows {
		if d := w.pos - pos; w.pos >= lo && w.pos < hi && max(d, -d) < best {
			val, ok, best = w.val, true, max(d, -d)
		}
	}
	if ok {
		return
	}
	for _, w := range r.windows {
		if w.pos < pos {
			val, ok = w.val, true
		}
	}
	return
}

func signedFact(name string) bool {
	for _, p := range []string{"closeVs", "change", "netVolume", "macd"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

const (
	bad     = -1
	neutral = 0
	good    = 1
)

// judge says whether a number is evidence for an indicator the line names, in the right direction.
func (r *reader) judge(n cited) int {
	lo, hi := r.clause(n.start)
	var spec, gen, after *mention
	for i := range r.mentions {
		m := &r.mentions[i]
		switch {
		case m.start < n.start && m.d.generic:
			gen = m
		case m.start < n.start:
			spec = m
		case after == nil && !m.d.generic && m.start >= n.end && m.start < hi && slices.ContainsFunc(m.d.facts, func(p string) bool { return strings.HasPrefix(p, "closeVs") }):
			after = m // "3.5% dưới SMA50": only the closeVs facts
		}
	}
	allowed := func(name string) bool {
		return spec != nil && hasFact(spec.d.facts, name) ||
			gen != nil && (spec == nil || gen.start > spec.start) && hasFact(gen.d.facts, name) ||
			after != nil && strings.HasPrefix(name, "closeVs") && hasFact(after.d.facts, name)
	}

	equal := false
	for _, f := range r.facts {
		v := f.v
		if n.million {
			if f.name != "avgVolume20Shares" {
				continue
			}
			v /= 1e6
		}
		if math.Abs(math.Abs(v)-n.value) > 0.5*math.Pow(10, -float64(n.dec))+1e-9 {
			continue
		}
		equal = true
		if !allowed(f.name) {
			continue
		}
		if m := factWin.FindStringSubmatch(f.name); m != nil {
			if w, ok := r.windowNear(n.start, lo, hi); ok && strconv.Itoa(w) != m[1] {
				continue
			}
		}
		if signedFact(f.name) && v != 0 {
			got := n.sign
			if got == 0 {
				got = direction(r.s[lo:n.start])
			}
			if got == 0 && after != nil {
				got = direction(r.s[n.end:after.start])
			}
			if got != 0 && (got > 0) != (v > 0) {
				continue
			}
		}
		return good
	}

	// The app's own thresholds ("RSI below 30") are context, but the claim about the real value must hold.
	if spec != nil && spec.d.thrFact != "" && slices.Contains(spec.d.thr, n.value) {
		ctx := r.s[lo:n.start]
		if cmp := words(cmpRe, ctx); len(cmp) > 0 {
			real, found := math.NaN(), false
			for _, f := range r.facts {
				if f.name == spec.d.thrFact {
					real, found = f.v, true
				}
			}
			dir := 0
			for _, m := range cmp {
				if w := ctx[m[0]:m[1]]; w != "ngưỡng" && w != "mức" && w != "threshold" {
					dir = 1
					if lowerCmp.MatchString(w) {
						dir = -1
					}
				}
			}
			if found && (dir == 0 || dir < 0 && real < n.value || dir > 0 && real > n.value) {
				return neutral
			}
			return bad
		}
	}
	if len(r.mentions) == 0 && equal {
		return neutral
	}
	return bad
}

// CheckEvidence compares the numbers of a conclusion with the indicators of t, line by line. A number
// is evidence when the indicator named before it (or "below SMA50" after it) has that value rounded to
// the decimals written, with the window length (20 bars) and the sign or direction (up, down) agreeing.
// Window lengths, indicator parameters, dates and years are not values. It returns the distinct
// matching numbers and the numbers that are not supported. Words it cannot read are not held against
// the writer: no direction word means any sign is accepted.
func CheckEvidence(conclusion string, t *Technical) (matched int, unsupported []string) {
	var facts []evFact
	for _, f := range Facts(t) {
		if f.Value != nil {
			facts = append(facts, evFact{f.Name, Round(*f.Value, f.Decimals)})
		}
	}
	seen := map[float64]bool{}
	for _, line := range strings.Split(conclusion, "\n") {
		line = bulletRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(line)), "")
		r := newReader(line, t.Bars, facts)
		for _, n := range r.nums {
			switch r.judge(n) {
			case good:
				if !seen[n.value] {
					seen[n.value] = true
					matched++
				}
			case bad:
				unsupported = append(unsupported, n.text)
			}
		}
	}
	return matched, unsupported
}
