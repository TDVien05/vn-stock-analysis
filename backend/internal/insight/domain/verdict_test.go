package domain

import "testing"

func TestCheckEvidenceAcceptsRoundedFactsOnly(t *testing.T) {
	tech := &Technical{Bars: 247, LastClose: 20.75, VsSMA200: ptr(-5.2), RSI14: ptr(41.8), SMA20: ptr(20.86)}
	n, bad := CheckEvidence("- Giá dưới SMA200 5,2%; RSI14 là 41.8\n- SMA20 ở 20.86 (2025)", tech)
	if n != 3 || len(bad) != 0 {
		t.Fatalf("matched %d, unsupported %v", n, bad)
	}
	if _, bad := CheckEvidence("- Biên lợi nhuận 31.5%, ngưỡng RSI 70", tech); len(bad) != 1 || bad[0] != "31.5" { // 70 is the app's own RSI threshold
		t.Fatalf("invented numbers must be reported, got %v", bad)
	}
}

func TestSplitAndParseVerdict(t *testing.T) {
	text := "Tổng quan\nabc\n**Kết luận:**\nChưa nên mua\n- RSI 27.4%"
	before, body, ok := SplitConclusion(text, "Kết luận")
	if !ok || before != "Tổng quan\nabc" {
		t.Fatalf("split: %q %v", before, ok)
	}
	if v, ok := ParseVerdict(body, "vi"); !ok || v != VerdictNotYet {
		t.Fatalf("verdict %q %v", v, ok)
	}
	if v, _ := ParseVerdict("Nên mua.\n- x", "vi"); v != VerdictBuy {
		t.Fatalf("got %q", v)
	}
	if _, ok := ParseVerdict("Có thể cân nhắc", "vi"); ok {
		t.Fatal("a free-form first line is not a verdict")
	}
}

func TestTradePricesStayRefusedWhenBuySellIsAllowed(t *testing.T) {
	if ContainsTradePrice("Nên mua vì RSI 27.4%") >= 0 {
		t.Fatal("a buy verdict alone is allowed in verdict mode")
	}
	if ContainsTradePrice("Nên mua, giá mục tiêu 120") < 0 || ContainsTradePrice("cắt lỗ tại 95") < 0 {
		t.Fatal("price targets and stop prices stay refused")
	}
}
