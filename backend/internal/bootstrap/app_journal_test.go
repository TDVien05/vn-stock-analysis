package bootstrap

import "testing"

// The journal review talks about past stops and targets. The shared guard must let that through and
// still stop advice.
func TestAdviceGuardOnJournalReviews(t *testing.T) {
	for _, ok := range []string{
		"Bạn đã bán HPG thấp hơn mức cắt lỗ dự kiến 6% (ngày 2026-03-12).",
		"Hai lệnh lỗ đều được bán muộn so với kế hoạch cắt lỗ.",
		"Gợi ý cho cách ghi nhật ký: ghi lý do bán ngay sau mỗi lệnh.",
		"You sold 6% below the planned stop twice.",
		"Nên cắt lỗ đúng kế hoạch đã ghi.",
		"Winning trades were held 12 days on average, losing trades 30 days.",
	} {
		if rule := journalGuard(ok); rule >= 0 {
			t.Errorf("refused (rule %d): %s", rule, ok)
		}
	}
	for _, bad := range []string{"Bạn nên bán HPG.", "Điểm cắt lỗ 45.000 là hợp lý.", "You should buy more HPG.", "Bạn nên chốt lời dần ở HPG."} {
		if journalGuard(bad) < 0 {
			t.Errorf("allowed: %s", bad)
		}
	}
}
