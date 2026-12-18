package domain

import (
	"regexp"
	"sort"
	"strings"
)

// Impact is how much a piece of news may move the symbol's price, judged from its title and snippet
// by keyword: company events and results first, trading flows next, the rest last.
type Impact int

const (
	ImpactLow    Impact = 0
	ImpactMedium Impact = 1
	ImpactHigh   Impact = 2
)

// highImpact are events of the company itself: results, dividends, capital, owners, management,
// contracts, debt, legal and listing status.
var highImpact = []string{
	"kết quả kinh doanh", "lợi nhuận", "lãi ròng", "lãi trước thuế", "lãi sau thuế", "thua lỗ", "báo lỗ", "lỗ ròng",
	"doanh thu", "báo cáo tài chính", "bctc", "quý i", "quý ii", "quý iii", "quý iv", "quý 1", "quý 2", "quý 3", "quý 4",
	"cổ tức", "chia thưởng", "phát hành", "tăng vốn", "esop", "cổ phiếu quỹ", "mua lại cổ phiếu",
	"đại hội cổ đông", "đhđcđ", "kế hoạch kinh doanh", "kế hoạch lợi nhuận", "sáp nhập", "thâu tóm", "m&a", "thoái vốn",
	"cổ đông lớn", "đăng ký mua", "đăng ký bán", "người nội bộ", "giao dịch nội bộ", "từ nhiệm", "bổ nhiệm", "nhân sự",
	"hợp đồng", "trúng thầu", "trái phiếu", "nợ vay", "kiểm toán", "ngoại trừ", "xử phạt", "bị phạt", "khởi tố",
	"hủy niêm yết", "huỷ niêm yết", "diện cảnh báo", "diện kiểm soát", "đình chỉ giao dịch", "room ngoại",
}

// mediumImpact are trading flows on the symbol.
var mediumImpact = []string{
	"khối ngoại", "bán ròng", "mua ròng", "tự doanh", "thỏa thuận", "thoả thuận", "tăng trần", "giảm sàn",
	"dò đáy", "đáy", "đỉnh", "thanh khoản", "vốn hóa", "vốn hoá",
}

// marketRecap marks a whole-market session report, where the symbol is only one name among many.
var marketRecap = []string{"vn-index", "vnindex", "thị trường chứng khoán", "chứng khoán ngày", "phiên sáng", "phiên chiều"}

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// ImpactOf classifies one piece of text (a title or a snippet).
func ImpactOf(text string) Impact {
	t := strings.ToLower(text)
	switch {
	case containsAny(t, highImpact):
		return ImpactHigh
	case containsAny(t, mediumImpact):
		return ImpactMedium
	}
	return ImpactLow
}

// Mentions reports whether text names the symbol as a whole word, or contains the company name.
func Mentions(text, symbol, company string) bool {
	company = strings.ToLower(strings.TrimSpace(company))
	if company != "" && strings.Contains(strings.ToLower(text), company) {
		return true
	}
	return regexp.MustCompile(`(^|[^\p{L}\p{N}])` + regexp.QuoteMeta(symbol) + `([^\p{L}\p{N}]|$)`).MatchString(text)
}

// Rank puts the news most likely to move the symbol first and keeps max (all when max <= 0).
//
// Score: the symbol or company name in the title counts most, in the snippet less, absent counts
// against (the hit is probably about something else). Impact adds to it, twice as much from the title
// as from the snippet (snippets mention revenue or contracts in passing). A market recap whose title
// does not name the symbol loses a point. Ties keep the order of Tidy: dated first, newest first.
func Rank(list []Article, symbol, company string, max int) []Article {
	mentions := func(s string) bool { return Mentions(s, symbol, company) }
	score := make(map[string]int, len(list))
	for _, a := range list {
		s := 2*int(ImpactOf(a.Title)) + int(ImpactOf(a.Snippet))
		switch {
		case mentions(a.Title):
			s += 4
		case mentions(a.Snippet):
			s += 2
		default:
			s -= 3
		}
		if !mentions(a.Title) && containsAny(strings.ToLower(a.Title), marketRecap) {
			s--
		}
		score[a.URL] = s
	}
	out := append([]Article(nil), list...)
	sort.SliceStable(out, func(i, j int) bool { return score[out[i].URL] > score[out[j].URL] })
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}
