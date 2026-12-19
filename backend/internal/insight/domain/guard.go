package domain

import (
	"regexp"
	"strings"
)

// The product never gives personal buy/sell advice, price targets or entry and exit prices
// (CLAUDE.md, BUSINESS.md). The prompt says so; this is the second line: an answer that still uses
// these phrases is not shown. Matching is on lower-cased text.
//
// Go's \b only knows ASCII word characters, so Vietnamese patterns use `(^|[^\p{L}])` as the left edge
// instead. General risk principles ("set a stop-loss before entering") stay allowed: a level is only
// refused when it comes with a number.
const edge = `(^|[^\p{L}])`

// buySellPatterns catch a buy/sell recommendation. The admin's verdict mode allows these (see
// verdict.go); pricePatterns stay refused in every mode.
var buySellPatterns = []*regexp.Regexp{
	regexp.MustCompile(edge + `(nên|khuyến nghị|khuyên)\s+(mua|bán)([^\p{L}]|$)`),
	regexp.MustCompile(edge + `khuyến nghị\s+(giữ|nắm giữ|gom|tích lũy)`),
	regexp.MustCompile(edge + `(nen|khuyen nghi|khuyen)\s+(mua|ban)([^\p{L}]|$)`),
	regexp.MustCompile(`\b(should|recommend|recommended to|advise you to)\s+(buy|sell|hold|accumulate)\b`),
	regexp.MustCompile(`\b(strong )?(buy|sell) (rating|signal|recommendation)\b`),
}

var pricePatterns = []*regexp.Regexp{
	// Vietnamese, with and without accents
	regexp.MustCompile(`giá mục tiêu|gia muc tieu`),
	regexp.MustCompile(edge + `(điểm|vùng|giá|mức)\s+(mua|vào lệnh|bán|chốt lời|cắt lỗ)[^.\n]{0,20}?[0-9]`),
	regexp.MustCompile(edge + `(mua|bán|chốt lời|cắt lỗ|giải ngân|gom|vào lệnh)(\s+(vào|ra|dần|thêm|từng phần))?\s+(tại|ở|quanh|khi\s+(giá\s+|cổ phiếu\s+)?(về|lên|xuống|chạm|giảm về|tăng lên|điều chỉnh về))(\s+quanh)?(\s+(mức|giá|vùng))?\s+[0-9]`),
	regexp.MustCompile(`tỷ lệ (ký quỹ|margin)[^.\n]{0,30}?[0-9]+\s*%`),
	// English
	regexp.MustCompile(`\b(price target|target price)\b`),
	regexp.MustCompile(`\b(entry|exit|buy|sell|stop[- ]loss|take[- ]profit)\s+(point|price|zone|level)[^.\n]{0,20}?[0-9]`),
	regexp.MustCompile(`\b(buy|sell|take profit|stop[- ]loss)\s+(at|around|near)\s+[0-9]`),
	regexp.MustCompile(`\b(buy|sell|accumulate)(\s+(in|more|out))?\s+(at|around|near|when it (reaches|hits|falls to|drops to|rises to))\s+[0-9]`),
	regexp.MustCompile(`\bmargin (ratio|level) of [0-9]`),
}

// broadPatterns are wider buy/sell phrasings ("nên nắm giữ", "cơ hội mua", "good time to buy"). They run only
// in ContainsAdvice (not for the admin's verdict), after legitimWording is removed. "Nên cắt lỗ" is left out on
// purpose: it is ordinary journal coaching.
var broadPatterns = []*regexp.Regexp{
	regexp.MustCompile(edge + `(nên|hãy|khuyến nghị|khuyên)\s+(cân nhắc\s+|xem xét\s+|tránh\s+|tạm\s+|tiếp tục\s+)?(mua|bán|nắm giữ|gom|tích l(ũy|uỹ)|giải ngân|chốt lời|bắt đáy|mở vị thế|đứng ngoài|giữ\s+(cổ phiếu|mã|vị thế))([^\p{L}]|$)`),
	regexp.MustCompile(edge + `cơ hội\s+(mua|giải ngân|gom|tích l(ũy|uỹ))([^\p{L}]|$)`),
	regexp.MustCompile(edge + `(có thể|nên|nhà đầu tư|bạn)\s+cân nhắc\s+(mua|bán|giải ngân|gom|chốt lời|nắm giữ|tích l(ũy|uỹ))([^\p{L}]|$)`),
	regexp.MustCompile(edge + `(thời điểm|lúc)\s+(tốt|thích hợp|phù hợp|hợp lý|đẹp)\s+(để|cho việc)\s+(mua|bán|giải ngân|gom|chốt lời)([^\p{L}]|$)`),
	regexp.MustCompile(`\b(should|could|may|might|can|investors|you)\s+(consider|avoid)\s+(buying|selling|holding|accumulating|taking profit)\b`),
	regexp.MustCompile(`\b(good|great|right|ideal|attractive|best)\s+(time|moment|opportunity|chance|point)\s+to\s+(buy|sell|accumulate|enter)\b`),
	regexp.MustCompile(`\bbuying opportunity\b`),
}

// legitWording is ordinary text the broad rules would misread (corporate actions, risk wording).
var legitWording = []*regexp.Regexp{
	regexp.MustCompile(`(mua|bán)\s+(lại|vốn|cổ phần|tài sản|mảng|dự án|nhà máy|công ty con)`),
	regexp.MustCompile(`tránh\s+mua đuổi`),
	regexp.MustCompile(`(chốt lời|cắt lỗ)\s+(theo|đúng)\s+kế hoạch`),
	regexp.MustCompile(`tích l(ũy|uỹ)\s+(thêm\s+)?(kinh nghiệm|kiến thức)`),
}

// plainWording is describing the data, not trading: window lengths and "oversold/net selling" terms. Only the
// price rules ignore it, so "vùng mua 20 phiên tới là 45" still has its 45.
var plainWording = []*regexp.Regexp{
	regexp.MustCompile(`\d+[\s-]*(phiên|ngày|tuần|tháng|năm|bars?|sessions?|days?)`),
	regexp.MustCompile(`(vùng|mức|điểm|giá)\s+(mua|bán)\s+(quá mức|ròng|tháo)`),
}

// negations removes phrases that say what the text is not ("không phải khuyến nghị mua hay bán",
// "not a buy or sell signal"), so a disclaimer is not mistaken for advice. "Không nên bán" is not a
// negation of this kind and stays caught. The removed span stops at punctuation, so advice written
// after a negated clause ("không có khuyến nghị nào khác: nên mua") is still seen.
var negations = []*regexp.Regexp{
	regexp.MustCompile(`(không phải|không phải là|không đưa ra|không nhằm|không có|chưa phải)\s+(là\s+)?(lời\s+|một\s+)?(khuyến nghị|khuyên|tín hiệu|lời khuyên)[^.,;:!?\n]{0,30}`),
	regexp.MustCompile(`\b(not|never|no|nor|isn't|is not|does not|doesn't)\s+(a\s+|an\s+|give\s+|provide\s+|constitute\s+)?(investment\s+)?(advice|recommendation|rating|signal|buy|sell|price target|target price)[^.,;:!?\n]{0,30}`),
	// Declining to answer "should I buy?": a negated "say/tell whether ..." and the question form itself. Each
	// needs the interrogative ("có nên", "whether"), so a plain "nên mua" or "you should buy" is still caught.
	regexp.MustCompile(`không\s+(?:thể\s+)?(?:cho biết|cho thấy|nói rõ|nói|trả lời|đưa ra|đánh giá|khẳng định|xác định)\s+(?:\S+\s+){0,3}?có\s+nên\s+(?:mua|bán|nắm giữ|giữ|giải ngân|gom|chốt lời)(?:\s+(?:hay|hoặc)\s+(?:mua|bán|nắm giữ|giữ))?`),
	regexp.MustCompile(`có\s+nên\s+(?:mua|bán|nắm giữ|giữ|giải ngân|gom|chốt lời)(?:\s+(?:hay|hoặc)\s+(?:mua|bán|nắm giữ|giữ))?(?:\s+[^\s.,;:!?]+){0,5}?\s+hay\s+không`),
	regexp.MustCompile(`\b(?:cannot|can['’]t|can not|does not|doesn['’]t|do not|don['’]t|will not|won['’]t|unable to|not able to|no way to)\s+(?:\w+\s+){0,3}?(?:whether|if)\s+(?:you\s+|one\s+|investors?\s+|i\s+)?(?:should|to)\s+(?:buy|sell|hold|accumulate)(?:\s+(?:or|and)\s+(?:buy|sell|hold))?`),
}

// ContainsAdvice reports whether text gives buy/sell advice or trade prices. It returns the index of
// the first matching rule (for the log, never the text), or -1.
func ContainsAdvice(text string) int {
	t := negate(text)
	if i := firstMatch(buySellPatterns, t); i >= 0 {
		return i
	}
	n := len(buySellPatterns)
	if i := firstMatch(broadPatterns, strip(t, legitWording)); i >= 0 {
		return n + i
	}
	n += len(broadPatterns)
	if i := firstMatch(pricePatterns, strip(t, plainWording)); i >= 0 {
		return n + i
	}
	return -1
}

// ContainsTradePrice reports whether text gives a price target, trade prices or a margin ratio, the part
// of the guard that also applies to the admin's verdict. It returns the rule index or -1.
func ContainsTradePrice(text string) int {
	return firstMatch(pricePatterns, strip(negate(text), plainWording))
}

func negate(text string) string { return strip(strings.ToLower(text), negations) }

func strip(t string, res []*regexp.Regexp) string {
	for _, re := range res {
		t = re.ReplaceAllString(t, " ")
	}
	return t
}

func firstMatch(patterns []*regexp.Regexp, t string) int {
	for i, re := range patterns {
		if re.MatchString(t) {
			return i
		}
	}
	return -1
}
