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
		{"maxDrawdownPct", t.DrawdownMaxPct, 1}, {"drawdownFromPeakPct", t.DrawdownNowPct, 1},
		{"avgTradingValue20BarsBillionVnd", t.AvgValue20, 1},
		{"supportLine", t.Support, 2}, {"resistanceLine", t.Resistance, 2},
		{"closeVsSupportPct", t.VsSupport, 1}, {"closeVsResistancePct", t.VsResistance, 1},
		{"vsIndex20BarsPts", t.VsIndex20, 1}, {"vsIndex60BarsPts", t.VsIndex60, 1}, {"vsIndex120BarsPts", t.VsIndex120, 1}, {"vsIndex250BarsPts", t.VsIndex250, 1},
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
	// bodyThr are more thresholds accepted in the body of a reading, where "30-70" explains an indicator.
	bodyThr []float64
}

func def(pattern string, generic bool, facts ...string) mentionDef {
	return mentionDef{re: regexp.MustCompile(pattern), generic: generic, facts: facts}
}

func withThr(d mentionDef, fact string, thr ...float64) mentionDef {
	d.thr, d.thrFact = thr, fact
	return d
}

func withBodyThr(d mentionDef, fact string, thr ...float64) mentionDef {
	d.bodyThr, d.thrFact = thr, fact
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
		def(`[-−–]di\d*|di[-−–]|minus\s*di\d*`, false, "minusDi*"),
		withBodyThr(def(`atr\d*`, false, "atr*"), "atr14PctOfPrice", GradeATRMet, GradeATRPartial),
		withBodyThr(def(`bollinger`, false, "bollinger*"), "bollingerWidthRankIn120BarsPct", 20, 80),
		withBodyThr(def(`khối lượng|thanh khoản|volume|obv|liquidity`, false, "netVolume*", "lastVolume*", "avgVolume*", "avgTradingValue*"), "netVolume20BarsPct", 10),
		withBodyThr(def(`giá trị giao dịch|trading value|turnover`, false, "avgTradingValue*"), "avgTradingValue20BarsBillionVnd", GradeValuePartial, GradeValueMet),
		def(`hỗ trợ|support`, false, "supportLine", "closeVsSupportPct"),
		def(`kháng cự|resistance`, false, "resistanceLine", "closeVsResistancePct"),
		def(`vn-?index|thị trường chung|vsindex\w*`, false, "vsIndex*"),
		def(`sụt giảm|mức sụt|drawdown\w*|maxdrawdownpct|mức giảm (?:lớn|sâu) nhất|(?:mức )?giảm tối đa|sụt tối đa`, false, "maxDrawdownPct", "drawdownFromPeakPct"),
		def(`fall(?:s|en)?`, false, "maxDrawdownPct", "drawdownFromPeakPct", "change*"), // "a 12% fall from the peak", "the price has fallen 3.6%"
		def(`đỉnh|cao nhất|high(?:est|s)?\d*|peaks?`, false, "high*", "closeVsHigh*", "closeInRange60Pct", "maxDrawdownPct", "drawdownFromPeakPct"),
		def(`đáy|thấp nhất|low(?:est|s)?\d*`, false, "low*", "closeVsLow*", "closeInRange60Pct"),
		withBodyThr(def(`vùng|biên|range\d*|vị trí|closeinrange\w*`, false, "closeInRange60Pct"), "closeInRange60Pct", 0, 20, 50, 80, 100),
		def(`biên độ|amplitude`, false, "high*", "low*", "closeVsHigh*", "closeVsLow*", "closeInRange60Pct"), // after the line above: it wins the tie
		def(`giá|đóng cửa|price|closed?|closing`, true, "lastClose", "change*", "closeVs*", "closeInRange60Pct"),
		def(`thay đổi|tăng|giảm|changes?|rose|fell|up|down|gain|lost`, true, "change*"),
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
	// Grouped numbers with a decimal part in the other separator (1.284,56 or 1,284.56) first, then grouped integers.
	numberRe  = regexp.MustCompile(`\d{1,3}(?:\.\d{3})+,\d+|\d{1,3}(?:,\d{3})+\.\d+|\d{1,3}(?:[.,]\d{3}){2,}|\d+(?:[.,]\d+)?`)
	windowRe  = regexp.MustCompile(`(\d+)[\s-]*(?:daily\s+)?(?:phiên|ngày|thanh(?:\s+ngày)?|bars?|sessions?|days?)`)
	maParamRe = regexp.MustCompile(`(?:sma|ma|đường trung bình)[\s(]*(\d+)`)
	oscParam  = regexp.MustCompile(`(?:rsi|adx|atr|di)[\s(]*(\d+)`)
	fixedRe   = regexp.MustCompile(`macd[\s(]*12\D{1,3}26\D{1,3}9|bollinger[\s(]*20\s*[,/]\s*2|\d{4}-\d{2}-\d{2}|\d{1,2}/\d{1,2}(?:/\d{4})?|^\d+[.)]\s`)
	clauseRe  = regexp.MustCompile(`[,;.]\s|\s(?:và|and|nhưng|but|trong khi|while)\s`)
	factWin   = regexp.MustCompile(`^(?:high|low|closeVsHigh|closeVsLow|change|vsIndex)(\d+)`)
	bulletRe  = regexp.MustCompile(`^[-•*]\s+`)
	negatedRe = regexp.MustCompile(`(?:^|[^\p{L}])(?:không|chưa|not)\s+$`)
	cmpRe     = regexp.MustCompile(`dưới|trên|vượt|ngưỡng|mức|below|above|over|under|threshold`)
	lowerCmp  = regexp.MustCompile(`dưới|below|under`)
	// In a body a threshold is explained in more ways than in a conclusion. A bare "hơn" reads as "more than",
	// so every "<lower adjective> hơn" must be listed before it, in both lists.
	bodyCmpRe    = regexp.MustCompile(`kém hơn|ít hơn|ít nhất|ít ra|ít nhiều|ít\s+\p{L}+(?:\s+\p{L}+)?\s+hơn|sâu hơn|yếu hơn|hẹp hơn|nhẹ hơn|chậm hơn|ngắn hơn|không quá|dưới|trên|vượt|ngưỡng|below|above|over|under|threshold|thấp hơn|nhỏ hơn|cao hơn|lớn hơn|tối đa|tối thiểu|ít nhất|từ\s*$|at most|at least|less than|lower than|more than|higher than|up to|exceeds?|[<>≤≥]=?|hơn`)
	bodyLowerCmp = regexp.MustCompile(`kém hơn|ít hơn|ít\s+\p{L}+(?:\s+\p{L}+)?\s+hơn|yếu hơn|hẹp hơn|nhẹ hơn|chậm hơn|ngắn hơn|không quá|dưới|below|under|thấp hơn|nhỏ hơn|tối đa|at most|less than|lower than|up to|[<≤]`)
	cmpNegatedRe = regexp.MustCompile(`(?:^|[^\p{L}])(?:không|chưa|not|neither|nor)\s+(?:nằm\s+|being\s+|be\s+)?$`)
	// A failed check, or a value outside the band, states the threshold and nothing that can be compared here.
	failedRe  = regexp.MustCompile(`fail(?:s|ed)?|outside|(?:không|chưa)\s+(?:đạt|vào|thuộc|tới|đến|thỏa|thoả|đáp ứng)|ngoài\s+(?:vùng|khoảng|ngưỡng)|not\s+(?:in|within|inside)`)
	nextNumRe = regexp.MustCompile(`^\s*\d`)
	// ";" ends a clause only before a word: Vietnamese lists values with it ("-1,9%; -3,6% và -6,8%").
	sentenceEndRe = regexp.MustCompile(`[.!?](?:\s|$)|;\s*\p{L}`)
	failedAfterRe = regexp.MustCompile(`^%?\s*(?:failed|fails|was not met|is not met|không đạt|chưa đạt)`) // "the check for below 2.5% failed"
	windowListRe  = regexp.MustCompile(`\d+(?:-?\s*(?:,\s*(?:and|và)?|/|and|và|or|hoặc|hay)\s*\d+)+[\s-]*(?:daily\s+)?(?:phiên|ngày|thanh(?:\s+ngày)?|bars?|sessions?|days?)`)
	intRe         = regexp.MustCompile(`\d+`)
	negWords      = regexp.MustCompile(`giảm|thấp hơn|dưới|âm|mất|kém|below|under|down|fell|fall(?:s|en|ing)?|lower|lost|negative`)
	posWords      = regexp.MustCompile(`tăng|cao hơn|trên|vượt|dương|above|over|up|rose|higher|gain|positive`)
	// Strength words give a direction only against the index: "áp lực bán mạnh hơn" says nothing about a sign.
	negRel = regexp.MustCompile(`yếu hơn|underperform(?:ed|s)?|weaker|` + negWords.String())
	posRel = regexp.MustCompile(`mạnh hơn|outperform(?:ed|s)?|stronger|` + posWords.String())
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
func direction(s string, vsIndex bool) int {
	neg, pos := negWords, posWords
	if vsIndex {
		neg, pos = negRel, posRel
	}
	best, sign := -1, 0
	for _, d := range []struct {
		re   *regexp.Regexp
		sign int
	}{{neg, -1}, {pos, 1}} {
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

// windowList is several window lengths sharing one unit: "20, 60 and 120 bars". Body lines only.
type windowList struct {
	start, end int
	vals       []int
}

type cited struct {
	text       string
	start, end int
	value      float64
	dec        int
	sign       int     // explicit "-" or "+"
	unit       string  // what follows the number: million, billion, trillion, dong or empty
	alt        float64 // the other reading of "911.500" (911500) or "1,234" (1.234), 0 when there is none
	altDec     int     // decimals of alt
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
	lists    []windowList
	clauses  [][2]int
	nums     []cited
	body     bool // a line of the body of a reading, judged more leniently than a conclusion
}

func parseNumber(raw string) (v float64, dec int, ok bool) {
	s := raw
	if strings.Count(s, ",")+strings.Count(s, ".") > 1 {
		last := strings.LastIndexAny(s, ".,")
		sep := s[last : last+1]
		if other := map[string]string{",": ".", ".": ","}[sep]; strings.Count(s, sep) == 1 && strings.Contains(s, other) {
			s = strings.ReplaceAll(s[:last], other, "") + "." + s[last+1:] // 1.234,5 or 1,234.5: the last one is the decimal
		} else {
			s = strings.NewReplacer(",", "", ".", "").Replace(s) // 12,092,990
		}
	} else if i := strings.IndexByte(s, ','); i >= 0 {
		if len(s)-i-1 == 3 && s[:i] != "0" { // 0,131 is never a thousands group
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

func newReader(line string, bars int, facts []evFact, body bool) *reader {
	r := &reader{s: line, facts: facts, body: body}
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
	if body {
		for _, m := range windowListRe.FindAllStringIndex(line, -1) {
			next, _ := utf8.DecodeRuneInString(line[m[1]:])
			if l := (windowList{start: m[0], end: m[1]}); leftOK(m[0], true) && !unicode.IsLetter(next) {
				ok := true
				for _, d := range intRe.FindAllStringIndex(line[m[0]:m[1]], -1) {
					v, _ := strconv.Atoi(line[m[0]+d[0] : m[0]+d[1]])
					ok = ok && slices.Contains([]int{14, 20, 50, 60, 120, 200, 250, bars}, v)
					l.vals = append(l.vals, v)
				}
				if ok {
					masks = append(masks, [2]int{m[0], m[1]})
					r.lists = append(r.lists, l)
				}
			}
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
		rest := strings.TrimLeft(line[m[1]:], " ")
		if u := unitOf(rest); !ok || dec == 0 && v >= 1990 && v <= 2100 && !percentAfterRe.MatchString(rest) && (u == "" || u == "dong") { // a year, unless "2030 tỷ"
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
		if body && dec == 0 && plainInt(m[0], m[1]) && v >= 1 && v <= 9 && countsThings(rest) {
			continue
		}
		n.unit = unitOf(rest)
		if thousandsRe.MatchString(n.text) {
			n.alt, _ = strconv.ParseFloat(strings.Replace(n.text, ".", "", 1), 64)
		} else if commaThousandsRe.MatchString(n.text) {
			n.alt, _ = strconv.ParseFloat(strings.Replace(n.text, ",", ".", 1), 64) // 1,234 may be a decimal comma
			n.altDec = 3
		}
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

// windowOf is the window length a number belongs to: by its place next to a list ("over 20, 60 and 120 bars
// it changed 1, 2 and 3 percent", or the values first and the list after), else the nearest one.
func (r *reader) windowOf(n cited, lo, hi int) (val int, ok bool) {
	for _, l := range r.lists {
		if a, b := min(l.end, n.end), max(l.start, n.start); a < b && sentenceEndRe.MatchString(r.s[a:b]) {
			continue // a list in another sentence: "... 60 thanh (85,46). Số liệu 120 và 250 thanh ..."
		}
		i := 0 // numbers between the list and n
		for _, o := range r.nums {
			if o.start >= l.end && o.start < n.start || o.start > n.start && o.start < l.start {
				i++
			}
		}
		between := func(a, b int) bool {
			return slices.ContainsFunc(r.windows, func(w window) bool { return w.pos >= a && w.pos < b })
		}
		if n.start < l.start {
			if i = len(l.vals) - 1 - i; between(n.end, l.start) {
				continue
			}
		} else if between(l.end, n.start) || between(n.end, hi) {
			continue // "...; -6,8% trong 120 phiên": the number names its own window
		}
		if i >= 0 && i < len(l.vals) {
			return l.vals[i], true
		}
	}
	return r.windowNear(n.start, lo, hi)
}

func signedFact(name string) bool {
	for _, p := range []string{"closeVs", "change", "netVolume", "macd", "vsIndex"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// priceFacts are the facts in thousand VND: the ones a number written in dong may be.
var priceFacts = []string{"lastClose", "sma*", "macd", "macdSignal", "macdHistogram", "bollingerUpper", "bollingerLower",
	"high*", "low*", "supportLine", "resistanceLine"}

var (
	thousandsRe      = regexp.MustCompile(`^[1-9]\d{0,2}\.\d{3}$`) // 911.500: a decimal or a Vietnamese thousands separator
	commaThousandsRe = regexp.MustCompile(`^[1-9]\d{0,2},\d{3}$`)  // 1,234: a thousands separator or a decimal comma
	percentAfterRe   = regexp.MustCompile(`^(?:%|percent)`)
	// compoundRe: words that start like a unit but are not one ("tỷ lệ" is a ratio, "đồng thời" means "at the same time").
	compoundRe  = regexp.MustCompile(`^(?:tỷ\s+(?:lệ|trọng|suất|giá)|đồng\s+(?:thời|nghĩa|thuận|pha|loạt|bộ|hành))(?:[^\p{L}]|$)`)
	countRe     = regexp.MustCompile(`^(?:nhóm|tiêu chí|chỉ báo|tín hiệu|điểm|lý do|yếu tố|đường|groups?|criteria|criterion|indicators?|signals?|reasons?|factors?|points?)`)
	ofRe        = regexp.MustCompile(`^(?:trên|out of|of)\s+[1-9]`) // "3 trên 5 tiêu chí"
	hypRe       = regexp.MustCompile(`nếu|liệu|hay không|whether|if`)
	cueRe       = regexp.MustCompile(`(?:ngưỡng|vùng|threshold|zone|range)\s+(?:[^\s.,;:!?]+\s+){0,2}$|(?:mức|level)\s+$`)
	rangeBefore = regexp.MustCompile(`(\d+(?:[.,]\d+)?)(?:\s*(?:%|percent|billion|tỷ|đồng|vnd))*\s*(?:[-–−]|và|and|or|hoặc|to|đến)\s*$`)
	rangeAfter  = regexp.MustCompile(`^(?:\s*(?:%|percent|billion|tỷ|đồng|vnd))*\s*(?:[-–−]|và|and|or|hoặc|to|đến)\s*(\d+(?:[.,]\d+)?)`)
	valueRe     = regexp.MustCompile(`(?:là|ở|bằng|đạt|chạm|is|at|equals|reaches)(?:\s+(?:mức|đúng|level))?\s*$`)
	// thrValueRe is a value claim about the threshold itself ("ngưỡng quá mua là 70"); group 1 is the gap.
	thrValueRe = regexp.MustCompile(`(?:ngưỡng|threshold)((?:\s+[^\s.,;:!?]+){0,2})\s+(?:là|ở|bằng|đạt|chạm|is|at|equals|reaches)(?:\s+(?:mức|đúng|level))?\s*$`)
	// claimGapRe in that gap turns it back into a claim about the value now ("ngưỡng rồi là 70").
	claimGapRe = regexp.MustCompile(`(?:^|\s)(?:hiện|đang|khi|và|rồi|nhưng|now|currently|when|and|then|but)(?:\s|$)`)
)

// unitOf reads the unit written after a number: "tỷ", "nghìn tỷ", "triệu", "đồng" and their English forms.
// "nghìn đồng" stays empty: the value is already in thousand VND.
func unitOf(rest string) string {
	if compoundRe.MatchString(rest) {
		return ""
	}
	for _, u := range []struct{ word, unit string }{
		{"nghìn tỷ", "trillion"}, {"ngàn tỷ", "trillion"}, {"trillion", "trillion"}, {"tỷ", "billion"}, {"billion", "billion"},
		{"triệu", "million"}, {"million", "million"}, {"đồng", "dong"}, {"vnd", "dong"}, {"vnđ", "dong"},
	} {
		if strings.HasPrefix(rest, u.word) {
			if next, _ := utf8.DecodeRuneInString(rest[len(u.word):]); !unicode.IsLetter(next) {
				return u.unit
			}
		}
	}
	return ""
}

// countsThings tells whether a small whole number counts things ("3 nhóm tín hiệu"), not a value.
// Percentage points ("5 điểm %") are values.
func countsThings(rest string) bool {
	if ofRe.MatchString(rest) {
		return true
	}
	w := countRe.FindString(rest)
	if w == "" {
		return false
	}
	if next, _ := utf8.DecodeRuneInString(rest[len(w):]); unicode.IsLetter(next) {
		return false
	}
	if w == "điểm" || strings.HasPrefix(w, "point") {
		after := strings.TrimLeft(rest[len(w):], " ")
		if strings.HasPrefix(after, "%") || strings.HasPrefix(after, "phần trăm") || strings.HasPrefix(after, "percent") {
			return false
		}
	}
	return true
}

const (
	bad     = -1
	neutral = 0
	good    = 1
)

// judge says whether a number is evidence for an indicator the line names, in the right direction.
// "911.500" may be a decimal or 911500: it is judged as the decimal first, then as the whole number;
// "1,234" the other way round.
func (r *reader) judge(n cited) int {
	if v := r.judgeAs(n); v != bad || n.alt == 0 {
		return v
	}
	n.value, n.dec, n.alt = n.alt, n.altDec, 0
	return r.judgeAs(n)
}

func (r *reader) judgeAs(n cited) int {
	lo, hi := r.clause(n.start)
	afterFact := func(p string) bool { return strings.HasPrefix(p, "closeVs") || strings.HasPrefix(p, "vsIndex") }
	var spec, gen, after *mention
	for i := range r.mentions {
		m := &r.mentions[i]
		switch {
		case m.start < n.start && m.d.generic:
			gen = m
		case m.start < n.start:
			spec = m
		case after == nil && !m.d.generic && m.start >= n.end && m.start < hi && slices.ContainsFunc(m.d.facts, afterFact):
			after = m // "3.5% dưới SMA50", "5.2 điểm % so với VN-Index": only the relative facts
		}
	}
	allowed := func(name string) bool {
		return spec != nil && hasFact(spec.d.facts, name) ||
			gen != nil && (spec == nil || gen.start > spec.start) && hasFact(gen.d.facts, name) ||
			after != nil && afterFact(name) && hasFact(after.d.facts, name)
	}

	equal := false
	for _, f := range r.facts {
		v, val, tol := f.v, n.value, 0.5*math.Pow(10, -float64(n.dec))+1e-9
		switch n.unit {
		case "million":
			if f.name != "avgVolume20Shares" {
				continue
			}
			v /= 1e6
		case "billion", "trillion":
			if f.name != "avgTradingValue20BarsBillionVnd" {
				continue
			}
			if n.unit == "trillion" {
				val, tol = val*1000, tol*1000
			}
		case "dong":
			if val >= 1000 { // 20,750 dong is 20.75 thousand
				if !hasFact(priceFacts, f.name) {
					continue
				}
				val, tol = val/1000, tol/1000
			}
		}
		if math.Abs(math.Abs(v)-val) > tol {
			continue
		}
		equal = true
		if !allowed(f.name) {
			continue
		}
		if m := factWin.FindStringSubmatch(f.name); m != nil {
			if w, ok := r.windowOf(n, lo, hi); ok && strconv.Itoa(w) != m[1] {
				continue
			}
		}
		if signedFact(f.name) && v != 0 {
			got := n.sign
			if got == 0 {
				from := lo
				if spec != nil && !afterFact(f.name) && slices.ContainsFunc(r.nums, func(o cited) bool { return o.start >= lo && o.end <= spec.start }) {
					from = max(lo, spec.start) // "MACD 0,894 thấp hơn đường tín hiệu 0,959": the word is about the first number
				}
				got = direction(r.s[from:n.start], strings.HasPrefix(f.name, "vsIndex"))
			}
			if got == 0 && after != nil {
				got = direction(r.s[n.end:after.start], strings.HasPrefix(f.name, "vsIndex"))
			}
			if got != 0 && (got > 0) != (v > 0) {
				continue
			}
		}
		return good
	}

	if res, ok := r.threshold(n, spec, lo, hi); ok {
		return res
	}
	if len(r.mentions) == 0 && equal {
		return neutral
	}
	return bad
}

// threshold judges a number that is one of the app's own thresholds for an indicator the line names
// ("RSI below 30"). It is context, but the claim about the real value must hold. In a body, a threshold
// with no comparison word ("RSI in the 30-70 zone") is accepted, and any indicator named in the clause may
// own it. ok is false when the number is not a threshold.
func (r *reader) threshold(n cited, spec *mention, lo, hi int) (res int, ok bool) {
	has := func(m *mention) bool {
		return m != nil && m.d.thrFact != "" && (slices.Contains(m.d.thr, n.value) || r.body && slices.Contains(m.d.bodyThr, n.value))
	}
	owner := spec
	if r.body { // mentions are in text order: the last one before the number wins, else the first after it
		owner = nil
		for i := range r.mentions {
			if m := &r.mentions[i]; !m.d.generic && has(m) && (m.start < n.start || owner == nil) {
				owner = m
			}
		}
	}
	if !has(owner) {
		return 0, false
	}
	ctx := r.s[lo:n.start]
	cmps, lower := cmpRe, lowerCmp
	if r.body {
		cmps, lower = bodyCmpRe, bodyLowerCmp
		if len(words(failedRe, ctx)) > 0 || failedAfterRe.MatchString(r.s[n.end:max(n.end, min(hi, len(r.s)))]) {
			return neutral, true // "it fails the check of at least 20"
		}
		if m := thrValueRe.FindStringSubmatch(ctx); valueRe.MatchString(ctx) && (m == nil || claimGapRe.MatchString(m[1])) {
			return bad, true // "RSI is 70" claims the value, and the value is not 70
		}
	}
	real, found := math.NaN(), false
	for _, f := range r.facts {
		if f.name == owner.d.thrFact {
			real, found = f.v, true
		}
	}
	tv := n.value
	if n.sign < 0 {
		tv = -tv
	}
	compared, dir, negated := false, 0, false
	for _, m := range words(cmps, ctx) {
		if r.body && nextNumRe.MatchString(ctx[m[1]:]) {
			continue // "over 20 sessions": it compares with another number
		}
		compared = true
		if w := ctx[m[0]:m[1]]; w != "ngưỡng" && w != "mức" && w != "threshold" {
			dir, negated = 1, r.body && cmpNegatedRe.MatchString(ctx[:m[0]])
			if lower.MatchString(w) {
				dir = -1
			} else if w == "sâu hơn" {
				dir = 2 // deeper: larger in size, "âm 13,1%, sâu hơn ngưỡng -10%" or "ngưỡng 10%"
			}
		}
	}
	if !compared {
		return neutral, r.body && r.thresholdCue(n, owner, ctx)
	}
	holds := dir == 0 || dir < 0 && real < tv || dir == 1 && real > tv || dir == 2 && math.Abs(real) > math.Abs(tv) || r.body && real == tv
	if negated {
		holds = !holds || real == tv
	}
	if found && holds {
		return neutral, true
	}
	if r.body && len(words(hypRe, r.s[lo:min(hi, len(r.s))])) > 0 {
		return neutral, true // "will RSI cross 50 or not" claims nothing about now
	}
	return bad, true
}

// evidenceFacts are the facts of t that have a value, rounded as the model saw them.
func evidenceFacts(t *Technical) []evFact {
	var facts []evFact
	for _, f := range Facts(t) {
		if f.Value != nil {
			facts = append(facts, evFact{f.Name, Round(*f.Value, f.Decimals)})
		}
	}
	return facts
}

// CheckEvidence compares the numbers of a conclusion with the indicators of t, line by line. A number
// is evidence when the indicator named before it (or "below SMA50" after it) has that value rounded to
// the decimals written, with the window length (20 bars) and the sign or direction (up, down) agreeing.
// Window lengths, indicator parameters, dates and years are not values. It returns the distinct
// matching numbers and the numbers that are not supported. Words it cannot read are not held against
// the writer: no direction word means any sign is accepted.
func CheckEvidence(conclusion string, t *Technical) (matched int, unsupported []string) {
	facts := evidenceFacts(t)
	seen := map[float64]bool{}
	for _, line := range strings.Split(conclusion, "\n") {
		line = bulletRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(line)), "")
		r := newReader(line, t.Bars, facts, false)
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

// thresholdCue tells whether a number with no comparison word reads as a threshold: a cue word ("vùng
// trung tính 30-70", "ngưỡng 20") right before it, or the other end of a range of the owner's thresholds.
// Without it, a number that merely equals a threshold elsewhere in the line is not excused.
func (r *reader) thresholdCue(n cited, owner *mention, ctx string) bool {
	if cueRe.MatchString(ctx) {
		return true
	}
	isThr := func(s string) bool {
		v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		return err == nil && (slices.Contains(owner.d.thr, v) || slices.Contains(owner.d.bodyThr, v))
	}
	if m := rangeBefore.FindStringSubmatch(r.s[:n.start]); m != nil && isThr(m[1]) {
		return true
	}
	m := rangeAfter.FindStringSubmatch(r.s[n.end:])
	return m != nil && isThr(m[1])
}
