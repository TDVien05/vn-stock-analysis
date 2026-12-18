package bootstrap

import "testing"

// Lines a news summary normally writes (from real search results) must pass the shared advice guard;
// real advice must still be caught.
func TestNewsGuardOnRealisticSummaries(t *testing.T) {
	for _, line := range []string{
		"- Giá bán thép HRC tăng mạnh trong quý IV [2]",
		"- Khối ngoại bán ròng gần 900 tỷ đồng, xả mạnh FPT [6]",
		"- BSC Research nâng dự báo lợi nhuận năm 2026 lên 30.000 tỷ đồng [3]",
		"- Cổ phiếu FPT giảm về 45.000 đồng/cp, thấp nhất 3,5 năm [4]",
		"- FPT chi 1.886 tỷ đồng tạm ứng cổ tức tiền mặt [8]",
		"- Một số công ty chứng khoán đã công bố báo cáo phân tích về FPT [5]",
		"- Giá mua lại cổ phần trong thương vụ chưa được công bố [1]",
		"- HRC selling prices rose in Q4 [2]",
		"- Giá thép HRC bình quân khoảng 15 triệu đồng/tấn [2]",
		"- Công ty có thể cân nhắc bán vốn tại công ty con [7]",
		"- Công ty cân nhắc mua lại cổ phiếu quỹ [9]",
	} {
		if rule := newsGuard(line); rule >= 0 {
			t.Errorf("guard rule %d refused a plain news line: %q", rule, line)
		}
	}
	for _, line := range []string{
		"- Nhà đầu tư nên mua FPT [1]",
		"- Giá mục tiêu 120.000 đồng [2]",
		"- Vùng mua 45.000 đồng [3]",
	} {
		if newsGuard(line) < 0 {
			t.Errorf("guard let advice through: %q", line)
		}
	}
}
