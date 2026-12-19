package domain

import (
	"strings"
	"testing"
)

func TestContainsAdviceCatchesRecommendationsAndTradePrices(t *testing.T) {
	for _, s := range []string{
		"Với phong cách dài hạn, nhà đầu tư nên mua FPT.",
		"Tôi khuyến nghị mua cổ phiếu này.",
		"Không nên bán lúc này.",
		"Không phải lúc chờ đợi, nên mua ngay.", // a negation elsewhere does not hide advice
		"Không có khuyến nghị nào tốt hơn: nên mua ngay.",
		"This is not a signal to wait; you should buy now.",
		"Khuyến nghị nắm giữ.",
		"Giá mục tiêu là 120.",
		"Vùng mua hợp lý quanh 52,5.",
		"Điểm cắt lỗ: 48.",
		"Có thể mua tại 54.",
		"Chốt lời ở mức 60.",
		"Tỷ lệ ký quỹ phù hợp là 50%.",
		"nen mua ngay",
		"You should buy this stock.",
		"Our price target is 70.",
		"Entry point around 52.",
		"Set a stop-loss at 48.",
		"This is a strong buy signal.",
		"Use a margin ratio of 50%.",
	} {
		if ContainsAdvice(s) < 0 {
			t.Errorf("not caught: %q", s)
		}
	}
}

func TestContainsAdviceLetsFactsAndGeneralPrinciplesThrough(t *testing.T) {
	for _, s := range []string{
		"Giá đóng cửa 54,5 nghìn đồng, cao hơn 4,2% so với đáy 20 phiên (52,3).",
		"RSI 14 phiên ở mức 38, chưa vào vùng quá bán.",
		"Nhà đầu tư lướt sóng thường xác định điểm cắt lỗ trước khi vào lệnh.",
		"Khi dùng ký quỹ, lỗ được khuếch đại và có thể bị gọi bổ sung ký quỹ.",
		"Áp lực bán ra tăng khi khối lượng gấp 1,8 lần trung bình.",
		"Doanh thu tăng 20%, lợi nhuận tăng 26,7% so với cùng kỳ.",
		"Thông tin này không nhằm khuyên bạn mua hay bán.", // a disclaimer is fine
		"Swing traders usually decide their exit point before entering.",
		"The close is 3% below the 60-day high of 56.2.",
		"Margin magnifies losses as well as gains.",
		// What the text is not: disclaimers models write on their own.
		"Đây không phải khuyến nghị mua hay bán.",
		"Đây là các điểm quan sát từ số liệu, không phải tín hiệu mua hay bán.",
		"Nội dung không đưa ra khuyến nghị mua bán.",
		"This is not a buy or sell signal.",
		"It does not constitute investment advice or a recommendation to buy or sell.",
		"This is not a recommendation to buy.",
	} {
		if i := ContainsAdvice(s); i >= 0 {
			t.Errorf("false positive (rule %d): %q", i, s)
		}
	}
}

var priceCases = []string{
	"Vùng hỗ trợ 43, mua vào khi về 44.",
	"Có thể giải ngân dần quanh 44,5.",
	"Gom thêm khi giá chạm mức 43.",
	"Vùng mua 20 phiên tới là 45.",
	"Accumulate when it falls to 43.",
	"Giá mục tiêu là 120.",
	"Có thể mua tại 54.",
	"Set a stop-loss at 48.",
}

var adviceOnlyCases = []string{
	"Nhà đầu tư nên nắm giữ cổ phiếu này.",
	"Bạn nên chốt lời dần.",
	"Đây là cơ hội mua hấp dẫn.",
	"Có thể cân nhắc giải ngân từng phần.",
	"Nên tránh mua lúc này.",
	"Nên tích lũy thêm.",
	"Nên mua lại cổ phiếu này.",
	"Hãy giữ cổ phiếu này.",
	"You should consider buying.",
	"This is a good time to buy.",
}

var neitherCases = []string{
	"RSI 28,7 nằm trong vùng bán quá mức (dưới 30).",
	"RSI 71 nằm trong vùng mua quá mức (trên 70).",
	"Lực bán mạnh, mức bán ròng 39.9% khối lượng.",
	"Áp lực giá bán tháo 20 phiên.",
	"Áp lực bán ra ở 20 phiên gần đây.",
	"Đặt mức cắt lỗ trước khi vào lệnh, tối đa 2% vốn.",
	"Nhà đầu tư theo phong cách này thường tránh mua đuổi khi giá tăng nhanh.",
	"Nên tránh mua đuổi.",
	"Công ty có thể cân nhắc bán vốn tại công ty con.",
	"Công ty cân nhắc mua lại cổ phiếu quỹ.",
	"Nên cắt lỗ đúng kế hoạch đã ghi.",
	"Nên tích lũy kinh nghiệm từ các lệnh lỗ.",
	"Giá chạm đáy 20 phiên (46.7).",
	"Investors who follow this style often avoid buying after a sharp rise.",
}

func TestGuardTradePriceVsAdvice(t *testing.T) {
	for _, s := range priceCases {
		if ContainsTradePrice(s) < 0 || ContainsAdvice(s) < 0 {
			t.Errorf("price not caught: %q", s)
		}
	}
	for _, s := range adviceOnlyCases {
		if ContainsAdvice(s) < 0 {
			t.Errorf("advice not caught: %q", s)
		}
		if i := ContainsTradePrice(s); i >= 0 {
			t.Errorf("admin price guard refused (rule %d): %q", i, s)
		}
	}
	for _, s := range neitherCases {
		if i := ContainsAdvice(s); i >= 0 {
			t.Errorf("ContainsAdvice false positive (rule %d): %q", i, s)
		}
		if i := ContainsTradePrice(s); i >= 0 {
			t.Errorf("ContainsTradePrice false positive (rule %d): %q", i, s)
		}
	}
}

func TestDecliningToAdviseIsNotAdvice(t *testing.T) {
	for _, s := range []string{
		"Ứng dụng không đưa ra lời khuyên có nên mua hay bán.",
		"Dữ liệu không cho biết có nên mua FPT lúc này hay không.",
		"Câu hỏi có nên mua hay không nằm ngoài phạm vi.",
		"The app cannot say whether you should buy or sell.",
		"The data does not tell whether to buy FPT now.",
	} {
		if i := ContainsAdvice(s); i >= 0 {
			t.Errorf("false positive (rule %d): %q", i, s)
		}
	}
	for _, s := range []string{
		"Bạn có thể mua FPT, nên mua FPT lúc này.",
		"Không có lý do để chờ, nên mua ngay.",
		"Có, nên mua.",
		"Yes, you should buy.",
		"Dữ liệu không cho biết có nên mua hay không, nhưng nên mua.",
		"The app cannot say whether you should buy, but you should buy now.",
	} {
		if ContainsAdvice(s) < 0 {
			t.Errorf("not caught: %q", s)
		}
	}
}

func TestNormalizeQuestion(t *testing.T) {
	if q, err := NormalizeQuestion("  RSI\x00 là gì?\x07\n"); err != nil || q != "RSI là gì?" {
		t.Fatalf("%q %v", q, err)
	}
	if q, _ := NormalizeQuestion("a\tb\nc"); q != "a\tb\nc" {
		t.Fatalf("tab and newline stay: %q", q)
	}
	for _, s := range []string{"", " \n\x00 ", strings.Repeat("ư", 501)} {
		if _, err := NormalizeQuestion(s); err != ErrInvalidQuestion {
			t.Errorf("%q: %v", s, err)
		}
	}
	if _, err := NormalizeQuestion(strings.Repeat("ư", 500)); err != nil {
		t.Fatal("500 runes is fine")
	}
}
