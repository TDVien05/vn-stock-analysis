package domain

import (
	"slices"
	"strings"
	"testing"
)

var bodyHeadings = []string{"Tổng quan", "Mức đáp ứng tiêu chí của phong cách", "Kỹ thuật", "Rủi ro", "Điều cần theo dõi", "Nguyên tắc quản trị rủi ro chung"}

const removed = "Phần này đã được bỏ vì số liệu không khớp với dữ liệu."

func TestCheckBodyDropsBulletsAndOnlyTheBadSentenceOfAParagraph(t *testing.T) {
	text := "Tổng quan\n- RSI14 là 44.8.\n- Tăng trưởng 25% so với cùng kỳ.\nRủi ro\nGiá thấp hơn SMA50 3.5%. Doanh thu tăng 25%. ATR14 là 2.3%.\nKỹ thuật\nXu hướng: lợi nhuận tăng 40%, giá thấp hơn SMA50 3.5%."
	clean, bad, dropped := CheckBody(text, bodyHeadings, realTechnical(), removed)
	want := "Tổng quan\n- RSI14 là 44.8.\nRủi ro\nGiá thấp hơn SMA50 3.5%. ATR14 là 2.3%.\nKỹ thuật\n" + removed
	if clean != want || dropped != 3 || !slices.Equal(bad, []string{"25", "40"}) {
		t.Fatalf("dropped %d, bad %v\n%s", dropped, bad, clean)
	}
}

func TestCheckBodyNotesAnEmptiedSectionAndKeepsHeadings(t *testing.T) {
	text := "Tổng quan\nRSI14 là 44.8.\n\nRủi ro\n- P/E là 12.4.\n- Biên lợi nhuận 31.5%.\n\nĐiều cần theo dõi\n- Theo dõi SMA50."
	clean, bad, dropped := CheckBody(text, bodyHeadings, realTechnical(), removed)
	want := "Tổng quan\nRSI14 là 44.8.\n\nRủi ro\n" + removed + "\n\nĐiều cần theo dõi\n- Theo dõi SMA50."
	if clean != want || dropped != 2 || len(bad) != 2 {
		t.Fatalf("dropped %d, bad %v\n%s", dropped, bad, clean)
	}
	// Without headings (a question's answer) nothing is added.
	if clean, _, _ := CheckBody("P/E là 12.4.", nil, realTechnical(), removed); clean != "" {
		t.Fatalf("%q", clean)
	}
}

func TestCheckBodyThresholdsAndCounts(t *testing.T) {
	fine := []string{
		"RSI14 là 44.8 nằm trong vùng 30-70.",
		"RSI14 ở vùng trung tính 30-70.",
		"RSI 44.8 dưới ngưỡng 70.",
		"Có 3 nhóm tín hiệu chưa đồng thuận, trong đó 2 nhóm nghiêng tiêu cực.",
		"3 trên 5 tiêu chí được đáp ứng một phần.",
		"There are 4 criteria and 3 signals.",
		"Vị trí giá nằm ở 34% của vùng 60 phiên, ngoài ngưỡng 20 và 80 của vùng.",
		"Độ rộng Bollinger xếp hạng 18%, dưới ngưỡng 20 nên dải đang hẹp.",
		"RSI14 có vượt ngưỡng 50 hay không là điều cần theo dõi.",
		"MACD ở mức -0,131, histogram 0,031.",
		"Từ đầu năm 2026 cổ phiếu này có RSI14 là 44.8.",
		"In 2025 shares of this stock had RSI14 at 44.8.",
		"Trong năm 2025 đồng thời RSI14 là 44.8.",
		"Trong năm 2025 tỷ trọng khối ngoại giảm, RSI14 là 44.8.",
		"Năm 2026 tỷ lệ RSI14 là 44.8.",
	}
	for _, l := range fine {
		if _, bad, _ := CheckBody(l, nil, realTechnical(), removed); len(bad) != 0 {
			t.Errorf("%q wrongly rejected: %v", l, bad)
		}
	}
	wrong := []string{
		"RSI14 là 44.8, dưới ngưỡng 30.",
		"RSI14 là 30.",
		"RSI14 là 44.8. Lợi nhuận tăng 30%.",
		"ADX14 là 19.9, doanh thu tăng 25%.",
		"RSI14 44.8 dưới ngưỡng 30 nên có thể sắp hồi.",
		"RSI14 đạt mức 70.",
		"Có 7 điểm % chênh lệch so với VN-Index.",
		"Doanh thu tăng trưởng 25%.",
		"Có 3 nhóm tín hiệu và giá tăng 12%.",
	}
	for _, l := range wrong {
		if _, bad, _ := CheckBody(l, nil, richTechnical(), removed); len(bad) == 0 {
			t.Errorf("%q must be rejected", l)
		}
	}
}

// A reading as the v8 prompt produced it, with different phrasings; every number is right.
const v8Reading = `Tổng quan
Cổ phiếu có 247 phiên dữ liệu, giá đóng cửa gần nhất là 20.75 nghìn đồng (dữ liệu đến ngày 2026-12-18).
Giá đang thấp hơn SMA50 (21.51) và SMA200 (21.15), nhưng chỉ lệch nhẹ so với SMA20 (20.86).
Trong 20 phiên giá thay đổi -1.9%, trong 60 phiên là -3.6% và trong 120 phiên là -6.8%.

Mức đáp ứng tiêu chí của phong cách
- Xu hướng dài hạn: giá thấp hơn SMA200 khoảng 1.9%, SMA50 cũng nằm trên giá, nên tiêu chí chỉ đáp ứng một phần.
- Biến động: ATR14 bằng 2.3% giá, mức biến động vừa phải.
- Thanh khoản: khối lượng trung bình 20 phiên là 12.1 triệu cổ phiếu, giá trị giao dịch trung bình khoảng 45.3 tỷ đồng.
- Sức mạnh so với thị trường: trong 120 phiên cổ phiếu chênh +1.0 điểm phần trăm so với VN-Index, và yếu hơn VN-Index 3.5 điểm trong 60 phiên.
- Mức giảm: sụt giảm lớn nhất từ đỉnh là -12.3% trong 247 phiên, hiện giá thấp hơn đỉnh 8.0%.

Kỹ thuật
Xu hướng: SMA20 (20.86) nằm dưới SMA50 (21.51), ADX14 ở 19.9 nên xu hướng chưa rõ, dưới ngưỡng 20.
Hướng của lực: -DI14 (25.7) cao hơn +DI14 (16.9), cho thấy lực giảm chiếm ưu thế.
Động lượng: RSI14 là 44.8, nằm trong vùng trung tính 30-70, histogram MACD là 0.031 (dương) còn MACD (-0.131) nằm trên đường tín hiệu (-0.163).
Dòng tiền: khối lượng ròng 20 phiên là -13.1%, khối lượng phiên cuối bằng 0.69 lần trung bình 20 phiên.
Bollinger (20, 2) có độ rộng 8.2%, đang hẹp hơn 18% các phiên trong 120 phiên gần nhất, nên có thể sắp biến động mạnh hơn.
Vị trí giá: giá nằm ở 34% của vùng 60 phiên, thấp hơn đỉnh 60 phiên (22.93) 9.5% và cao hơn đáy 60 phiên (19.65) 5.6%.
Hỗ trợ và kháng cự: đường hỗ trợ ở 20.12, giá cao hơn đường này 3.1%; đường kháng cự ở 22.5, giá thấp hơn 7.8%.

Rủi ro
- Giá thấp hơn SMA50 3.5% và SMA200 1.9%, cả hai đường trung bình đều đang nằm trên giá.
- Biên độ dao động 20 phiên gần đây giữa 19.65 và 21.85, tức giá cách đỉnh 20 phiên 5.0% và cách đáy 5.6%.
- Khối lượng ròng âm (-13.1%) cho thấy áp lực bán nhỉnh hơn trong 20 phiên, nhưng khối lượng phiên cuối chỉ bằng 0.69 lần trung bình nên lực cầu chưa rõ.
- Có 3 nhóm tín hiệu chưa đồng thuận, trong đó 2 nhóm nghiêng tiêu cực.

Điều cần theo dõi
- Giá có giữ được đáy 20 phiên (19.65) hay không, và có vượt được SMA50 (21.51) hay không.
- RSI14 có vượt ngưỡng 50 hay không; hiện là 44.8.
- Giá trị giao dịch trung bình 20 phiên (45.3 tỷ đồng) so với phiên gần nhất.

Nguyên tắc quản trị rủi ro chung
- Nhà đầu tư theo phong cách dài hạn thường chia nhỏ vốn và theo dõi biến động.`

func TestCheckBodyKeepsARealisticReadingUnchanged(t *testing.T) {
	clean, bad, dropped := CheckBody(v8Reading, bodyHeadings, richTechnical(), removed)
	if len(bad) != 0 || dropped != 0 || clean != v8Reading {
		t.Fatalf("wrongly rejected %v:\n%s", bad, clean)
	}
	if n := strings.Count(v8Reading, "\n"); n < 25 {
		t.Fatalf("the sample is only %d lines", n)
	}
}

func TestNumberStatsCountsEveryNumberAndAgreesWithCheckBody(t *testing.T) {
	text := "Tổng quan\n- RSI14 là 44.8.\n- Tăng trưởng 25% so với cùng kỳ.\nRủi ro\nATR14 là 2.3%. Doanh thu tăng 25%."
	checked, unsupported := NumberStats(text, bodyHeadings, realTechnical())
	_, bad, _ := CheckBody(text, bodyHeadings, realTechnical(), removed)
	if checked != 4 || unsupported != 2 || len(bad) != 1 { // "25" twice counts twice, once as distinct
		t.Fatalf("checked %d, unsupported %d, bad %v", checked, unsupported, bad)
	}
}

// The app's own grading thresholds (criteria.go) may appear in a body as context, never as a claim about the value.
func TestCheckBodyAcceptsTheGradingThresholds(t *testing.T) {
	fine := []string{
		"Biến động: ATR14 bằng 2.3% giá, dưới ngưỡng 2.5 nên tiêu chí được đáp ứng.",
		"ATR14 là 2.3%, trong vùng dưới 2.5 của tiêu chí biến động.",
		"Giá trị giao dịch trung bình 20 phiên là 45.3 tỷ đồng, trên ngưỡng 20 tỷ đồng.",
		"RSI14 là 44.8, chưa vào vùng 50 đến 70 của tiêu chí động lượng.",
		"ADX14 là 19.9, dưới ngưỡng 20.",
	}
	for _, l := range fine {
		if _, bad, _ := CheckBody(l, nil, richTechnical(), removed); len(bad) != 0 {
			t.Errorf("%q wrongly rejected: %v", l, bad)
		}
	}
	for _, l := range []string{
		"ATR14 là 2.3%, trên ngưỡng 4 nên biến động rất lớn.",
		"Giá trị giao dịch trung bình 20 phiên là 45.3 tỷ đồng, dưới ngưỡng 5 tỷ đồng.",
		"ATR14 là 4.",
	} {
		if _, bad, _ := CheckBody(l, nil, richTechnical(), removed); len(bad) == 0 {
			t.Errorf("%q must be rejected", l)
		}
	}
}

// Phrasings a live run (21/12/2026) had removed although every number was right: negated and failed checks,
// "at least"/"từ ... trở lên", two thresholds with units, and several windows sharing one unit.
func TestCheckBodyKeepsTheWaysGradesAreExplained(t *testing.T) {
	// The facts: ATR14 2.3%, ADX14 19.9, RSI14 44.8, trading value 45.3 billion, changes -1.9, -3.6, -6.8.
	for _, l := range []string{
		"Biến động: ATR14 là 2.3% giá, không trên 2.5% và không quá 4%.",
		"ATR14 is 2.3% of the price, at most 4 and less than 2.5.",
		"ATR14 là 2.3% (< 2.5), ADX14 là 19.9 (< 20).",
		"ADX14 là 19.9, thấp hơn 20.",
		"ADX14 là 19.9, chưa đạt 20.",
		"ADX14 is 19.9: it fails the check of at least 20.",
		"Thanh khoản: giá trị giao dịch bình quân 20 phiên là 45.3 tỷ đồng, từ 20 tỷ trở lên.",
		"The average trading value of 20 bars is 45.3 billion VND, above the 20 billion and 5 billion thresholds.",
		"Thay đổi giá 20, 60 và 120 phiên lần lượt là -1.9%, -3.6% và -6.8%.",
		"The price changed by -1.9%, -3.6% and -6.8% over 20, 60 and 120 bars.",
		"The 120- and 250-bar changes matter for this style.",
		"RSI14 là 44.8, nằm ngoài vùng 50 đến 70.",
		"Average trading value is 45.3 billion VND, neither below 20 nor below 5 billion.",
		"RSI14 là 44.8; ngưỡng quá mua là 70.",
		"RSI14 is 44.8 and the neutral threshold is 50.",
		// Phrasings of the I12 live run (21/12/2026) that were wrongly removed.
		"Thay đổi giá -1,9% sau 20 thanh và -3,6% sau 60 thanh.",
		"Changes: -1.9% over 20 bars and -3.6% over 60 daily bars.",
		"ADX14 là 19,9, không thỏa điều kiện từ 20 trở lên.",
		"ADX14 is 19.9; the check for at least 20 failed.",
		"ADX14 19,9 chỉ kém hơn 20 một chút.",
		"RSI14 là 44,8, kém hơn ngưỡng 50.",
		"RSI14 44,8, yếu hơn ngưỡng trung tính 50.",
		"Giá 20,75 thấp hơn SMA20 0,5%.",
		"ATR14 ở mức 2,3% giá, biến động nhẹ hơn ngưỡng 2,5%.",
		"ATR14 2,3% giá, hẹp hơn ngưỡng 4%.",
		"ADX14 19,9, chậm hơn ngưỡng 25.",
		// Review round 24: "hơn" before another word, ";" between listed values, "fallen" for a price change.
		"ATR14 2,3% giá, ít biến động hơn ngưỡng 2,5%.",
		"Thay đổi giá 20, 60 và 120 phiên lần lượt là -1,9%; -3,6% và -6,8%.",
		"The price has fallen 3.6% over 60 sessions.",
		"The price falls 1.9% over 20 bars.",
		"Giá thay đổi -1,9% và -3,6% trong 20 và 60 phiên; cổ phiếu yếu hơn VN-Index 3,5 điểm % trong 60 phiên.",
		"Khối lượng ròng 20 phiên âm 13,1%, sâu hơn ngưỡng -10%.",
	} {
		if _, bad, _ := CheckBody(l, nil, richTechnical(), removed); len(bad) != 0 {
			t.Errorf("%q wrongly rejected: %v", l, bad)
		}
	}
	for _, l := range []string{
		"ATR14 is 2.3%, at least 4.",
		"ADX14 là 19.9, cao hơn 25.",
		"Giá trị giao dịch trung bình 20 phiên là 45.3 tỷ đồng, thấp hơn 20 tỷ đồng.",
		"Thay đổi giá 20, 60 và 120 phiên lần lượt là -1.9%, -6.8% và -3.6%.",
		"ADX14 là 19.9, doanh thu tăng 20, 60 và 33 phần trăm.",
		"The average trading value over 20 sessions is 20 billion VND.",
		"Giá trị giao dịch trung bình trên 20 phiên là 5 tỷ đồng.",
		"Giá trị giao dịch ở mức trung bình 20 tỷ đồng.",
		"ATR14 ở mức trung bình 4% giá.",
		"Ngoài ra RSI14 là 70.",
		"RSI14 is not overbought at 50.",
		"RSI14 chưa quá mua khi ở mức 50.",
		"ADX14 không yếu với giá trị 25.",
		"ATR14 là 2.3% giá, không dưới 2.5%.",
		"RSI14 đang ở ngưỡng trung tính, hiện là 50.",
		"RSI14 vượt ngưỡng quá mua, đang là 70.",
		"RSI14 ở ngưỡng trung tính và hiện là 50.",
		"RSI14 chưa tới ngưỡng quá mua và đang là 70.",
		"RSI14 ở ngưỡng trung tính hiện là 50.",
		"RSI14 nằm quanh ngưỡng trung tính khi đạt 50.",
		"RSI14 vượt ngưỡng và đạt 70.",
		"RSI14 crossed the threshold and is 70.",
		"RSI14 nhắc tới ngưỡng rồi là 70.",
		"RSI14 mentions the threshold then is 70.",
		"Giá trị giao dịch trung bình 20 phiên đạt 2030 tỷ đồng.",
		"Thay đổi giá -6,8% sau 60 thanh.",
		"Thay đổi giá -1,9% sau 20 thanh. Số liệu 60 và 120 thanh: -6,8% và -3,6%.",
		"RSI14 hơn 70.",
		"ADX14 19,9, mạnh hơn ngưỡng 25.",
		"RSI14 44,8, mạnh hơn ngưỡng trung tính 50.",
		"ADX14 kém hơn 15.",
		"Giá 20,75 cao hơn SMA20 0,5%.",
		"Giá 20,75 mạnh hơn VN-Index 3,5 điểm % trong 60 phiên.",
	} {
		if _, bad, _ := CheckBody(l, nil, richTechnical(), removed); len(bad) == 0 {
			t.Errorf("%q must be rejected", l)
		}
	}
}

func TestParseNumberReadsBothSeparatorStyles(t *testing.T) {
	for raw, want := range map[string]float64{
		"0,131": 0.131, "1,234": 1234, "12,5": 12.5, "12,092,990": 12092990,
		"1.234,5": 1234.5, "1,234.5": 1234.5, "911.500": 911.5, "1.284,567": 1284.567,
	} {
		if v, _, ok := parseNumber(raw); !ok || v != want {
			t.Errorf("parseNumber(%q) = %v, want %v", raw, v, want)
		}
	}
}

func TestReaderKeepsAGroupedNumberWithItsDecimals(t *testing.T) {
	for line, want := range map[string]float64{
		"vnindex đóng cửa 1.284,56 điểm.": 1284.56, "vnindex closed at 1,284.56 points.": 1284.56,
		"giá trị 12.092.990 cổ phiếu.": 12092990, "vnindex 1.284.567 điểm.": 1284567,
	} {
		r := newReader(line, 0, nil, true)
		if len(r.nums) != 1 || r.nums[0].value != want {
			t.Errorf("%q: read %+v, want one number %v", line, r.nums, want)
		}
	}
}

func TestFallenReadsAsDown(t *testing.T) {
	tech := richTechnical()
	tech.Change20 = ptr(1.8913)
	if _, bad, _ := CheckBody("The price has fallen 1.9% over 20 bars.", nil, tech, removed); len(bad) == 0 {
		t.Fatal("a rise written as a fall must be rejected")
	}
}

func TestFallFromThePeakIsADrawdown(t *testing.T) {
	// 3.6 is the 60-bar change, not the drawdown (12.3): "peak" names the drawdown facts only.
	if _, bad, _ := CheckBody("Over 60 sessions, the largest fall from the peak was 3.6%.", nil, richTechnical(), removed); len(bad) == 0 {
		t.Fatal("a change cited as the drawdown must be rejected")
	}
	if _, bad, _ := CheckBody("Over 60 sessions, the largest fall from the peak was 12.3%.", nil, richTechnical(), removed); len(bad) != 0 {
		t.Fatalf("the real drawdown was rejected: %v", bad)
	}
}

// Review round 26: the twins of each keep line, so a fix that lets a right number through cannot let a wrong one through.
// Known limit: "X% below its peak" after another indicator is read with that indicator (the mention before
// the number wins), so a right drawdown there is removed; the safe side.
func TestRound26Twins(t *testing.T) {
	for l, ok := range map[string]bool{
		"RSI14 44,8, ít nhất cao hơn ngưỡng 30.":                     true,
		"RSI14 44,8, ít nhất cao hơn ngưỡng 50.":                     false,
		"RSI14 44,8, ít ra cao hơn ngưỡng 30.":                       true,
		"ATR14 2,3% giá, ít biến động hơn ngưỡng 2,5%.":              true,
		"RSI14 44,8, ít biến động hơn ngưỡng 30.":                    false,
		"The price has fallen 3.6% over 60 sessions.":                true,
		"The price has fallen 1.9% over 60 sessions.":                false,
		"Over 60 sessions the price fell 8.0%, 3.6% below its peak.": false,
		"Over 60 sessions the largest fall from the peak was 12.3%.": true,
		// Review round 27.
		"Giá thay đổi -1,9% và -3,6% trong 20 và 60 phiên; -6,8% trong 120 phiên.": true,
		"Giá thay đổi -3,6% và -6,8% trong 60 và 120 phiên; -3,6% trong 20 phiên.": false,
	} {
		_, bad, _ := CheckBody(l, nil, richTechnical(), removed)
		if ok != (len(bad) == 0) {
			t.Errorf("%q: want ok=%v, bad=%v", l, ok, bad)
		}
	}
}

func TestDeeperComparesSize(t *testing.T) {
	tech := richTechnical()
	for l, ok := range map[string]bool{
		"Khối lượng ròng 20 phiên âm 13,1%, sâu hơn ngưỡng 10%.":  true,
		"Khối lượng ròng 20 phiên âm 13,1%, sâu hơn ngưỡng -10%.": true,
	} {
		_, bad, _ := CheckBody(l, nil, tech, removed)
		if ok != (len(bad) == 0) {
			t.Errorf("%q: want ok=%v, bad=%v", l, ok, bad)
		}
	}
	tech.OBV20Pct = ptr(-5.0)
	if _, bad, _ := CheckBody("Khối lượng ròng 20 phiên âm 5,0%, sâu hơn ngưỡng 10%.", nil, tech, removed); len(bad) == 0 {
		t.Error("-5% is not deeper than -10%")
	}
}
