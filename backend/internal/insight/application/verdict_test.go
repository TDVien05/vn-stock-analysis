package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"stock-analysis/backend/internal/insight/domain"
)

func adminReq() domain.Request {
	r := req(domain.StyleLongTerm, false)
	r.Verdict = true
	return r
}

func TestAdminGetsAVerdictBackedByFacts(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)},
		"Tổng quan\nXu hướng tăng.\nKết luận\nNên mua\n- Giá đóng cửa 59\n- SMA20 ở 54.5")
	a, err := r.svc.Analyze(context.Background(), adminReq())
	if err != nil || a.Verdict != domain.VerdictBuy || r.chat.calls != 1 {
		t.Fatalf("got %q, %v, %d calls", a.Verdict, err, r.chat.calls)
	}
	if last := a.Sections[len(a.Sections)-1]; last != "Kết luận" {
		t.Fatalf("the conclusion is the last section, got %q", last)
	}
	if !strings.Contains(r.chat.system, `"Chưa nên mua"`) || strings.Contains(r.chat.system, "Never tell the reader to buy") {
		t.Fatal("the admin prompt allows a verdict")
	}

	plain := newRig(fakeCandles{list: candles(80)})
	b, _ := plain.svc.Analyze(context.Background(), req(domain.StyleLongTerm, false))
	if b.Verdict != "" || !strings.Contains(plain.chat.system, "Never tell the reader to buy") {
		t.Fatal("other users keep the no-advice prompt")
	}
}

func TestVerdictWithoutEvidenceBecomesNotEnoughData(t *testing.T) {
	invented := "Tổng quan\nx\nKết luận\nNên mua\n- Biên lợi nhuận 31.5%\n- P/E 12.4"
	r := newRig(fakeCandles{list: candles(80)}, invented)
	a, err := r.svc.Analyze(context.Background(), adminReq())
	if err != nil || r.chat.calls != 2 {
		t.Fatalf("%v, %d calls", err, r.chat.calls)
	}
	if !strings.Contains(r.chat.users[1], "wrong indicator or direction: 31.5, 12.4") {
		t.Fatalf("the retry names the invented numbers: %q", r.chat.users[1])
	}
	if a.Verdict != domain.VerdictInsufficient || strings.Contains(a.Text, "Nên mua") || !strings.Contains(a.Text, "Không đủ dữ liệu để kết luận") {
		t.Fatalf("an unsupported verdict is replaced: %q %q", a.Verdict, a.Text)
	}
}

func TestVerdictStillRefusesTradePrices(t *testing.T) {
	r := newRig(fakeCandles{list: candles(80)},
		"Kết luận\nNên mua\n- Giá đóng cửa 59, giá mục tiêu 150")
	if _, err := r.svc.Analyze(context.Background(), adminReq()); !errors.Is(err, domain.ErrAdvice) {
		t.Fatalf("a price target is refused even for the admin: %v", err)
	}
}
