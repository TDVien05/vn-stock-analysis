package domain

import (
	"slices"
	"testing"
)

func p2Technical() *Technical {
	return &Technical{Bars: 247, LastClose: 20.75, RSI14: ptr(28.7), Change60: ptr(-19.6), Change20: ptr(-8.1)}
}

func TestCheckEvidenceRejectsTheP2Sentences(t *testing.T) {
	cases := []struct {
		text    string
		matched int
		bad     []string
	}{
		{"- Giá giảm trong 20 phiên và 60 phiên gần đây.", 0, nil},
		{"- Giá tăng 19.6% trong 60 phiên.", 0, []string{"19.6"}},
		{"- RSI là 8.1, rất thấp.", 0, []string{"8.1"}},
		{"- RSI là 28.7, giá giảm 19.6% trong 60 phiên.", 2, nil},
	}
	for _, c := range cases {
		n, bad := CheckEvidence(c.text, p2Technical())
		if n != c.matched || len(bad) != len(c.bad) || len(bad) > 0 && bad[0] != c.bad[0] {
			t.Errorf("%q: matched %d, unsupported %v", c.text, n, bad)
		}
	}
}

func realTechnical() *Technical {
	return &Technical{
		Bars: 247, LastClose: 20.75,
		SMA20: ptr(20.8575), SMA50: ptr(21.5062), SMA200: ptr(21.153),
		VsSMA20: ptr(-0.5154), VsSMA50: ptr(-3.5162), VsSMA200: ptr(-1.9052),
		RSI14: ptr(44.8089), MACD: ptr(-0.13144), MACDSignal: ptr(-0.16284), MACDHistogram: ptr(0.031399),
		ATR14Pct: ptr(2.327), ADX14: ptr(19.8807), PlusDI: ptr(16.8662), MinusDI: ptr(25.6782),
		BBUpper: ptr(21.7103), BBLower: ptr(20.0047), BBWidthPct: ptr(8.1774), BBWidthRank120: ptr(18.3333),
		OBV20Pct: ptr(-13.0595), VolumeRatio20: ptr(0.68656), AvgVolume20: ptr(12092990),
		High20: ptr(21.85), Low20: ptr(19.65), VsHigh20: ptr(-5.0343), VsLow20: ptr(5.598),
		High60: ptr(22.93), Low60: ptr(19.65), VsHigh60: ptr(-9.5072), VsLow60: ptr(5.598),
		RangePos60: ptr(33.5366), Change20: ptr(-1.8913), Change60: ptr(-3.6229), Change120: ptr(-6.8253),
	}
}

const realConclusion = `Chưa nên mua
- Xu hướng: giá thấp hơn SMA50 là 3.5% và SMA20 (20.86) nằm dưới SMA50 (21.51), không đạt tiêu chí xu hướng.
- Sức mạnh xu hướng: ADX14 là 19.9, -DI14 (25.7) cao hơn +DI14 (16.9).
- Dòng tiền: khối lượng ròng 20 phiên là -13.1% và khối lượng gần nhất bằng 0.69 lần trung bình 20 phiên.
- Động lượng: RSI14 là 44.8, chưa cho thấy đà mạnh.
- Điểm mạnh nhất đi ngược kết luận: histogram MACD là 0.031 (dương), và độ rộng Bollinger đang ở mức 18% trong 120 phiên, nên có thể sắp có nhịp biến động, nhưng dữ liệu không cho biết hướng.`

func TestCheckEvidenceKeepsTheRealConclusion(t *testing.T) {
	n, bad := CheckEvidence(realConclusion, realTechnical())
	if n < 10 || len(bad) != 0 {
		t.Fatalf("matched %d, unsupported %v", n, bad)
	}
}

func TestCheckEvidenceLines(t *testing.T) {
	ok := []string{
		"- Giá thấp hơn đỉnh 20 phiên (21.85) là 5%, và cao hơn đáy 20 phiên (19.65) là 5.6%.",
		"- Thay đổi 20 phiên là -1.9%, 60 phiên là -3.6%, 120 phiên là -6.8%.",
		"- The close is 3.5% below SMA50 and 1.9% below SMA200.",
		"- Giá giảm 3.6% trong 60 phiên.",
		"- ADX 19.9 dưới ngưỡng 20.",
		"1. Khối lượng trung bình 20 phiên là 12.1 triệu, hay 12,092,990 cổ phiếu (ngày 16/12/2026).",
		"- MACD (12, 26, 9) là -0.131; Bollinger (20, 2) có độ rộng 8.2%.",
		"- RSI 14 là 44.8.",
		"- Áp lực bán mạnh hơn, khối lượng ròng 20 phiên 13.1%.",
	}
	for _, l := range ok {
		if n, bad := CheckEvidence(l, realTechnical()); len(bad) != 0 || n == 0 {
			t.Errorf("%q: matched %d, unsupported %v", l, n, bad)
		}
	}
	rejected := []string{
		"- SMA20 (21.51) nằm dưới SMA50 (20.86).",
		"- Giá cao hơn SMA50 là 3.5%.",
		"- Thay đổi 20 phiên là -3.6%.",
		"- RSI 44.8 dưới 30.",
	}
	for _, l := range rejected {
		if _, bad := CheckEvidence(l, realTechnical()); len(bad) == 0 {
			t.Errorf("%q must be rejected", l)
		}
	}
}

// vcbFixture and pnjFixture are real indicator snapshots (rounded as the model sees them).
func vcbFixture() *Technical {
	return &Technical{
		Bars: 272, LastClose: 46.7,
		SMA20: ptr(48.83), SMA50: ptr(52.532), SMA200: ptr(57.68265),
		VsSMA20: ptr(-4.362), VsSMA50: ptr(-11.102), VsSMA200: ptr(-19.04),
		RSI14: ptr(28.734), MACD: ptr(-1.5751), MACDSignal: ptr(-1.54), MACDHistogram: ptr(-0.03515),
		ATR14Pct: ptr(2.1005), ADX14: ptr(42.29), PlusDI: ptr(12.367), MinusDI: ptr(36.158),
		BBUpper: ptr(51.142), BBLower: ptr(46.518), BBWidthPct: ptr(9.47), BBWidthRank120: ptr(57.5),
		OBV20Pct: ptr(-39.95), VolumeRatio20: ptr(1.507), AvgVolume20: ptr(3831420),
		High20: ptr(50.9), Low20: ptr(46.7), VsHigh20: ptr(-8.2515), VsLow20: ptr(0),
		High60: ptr(58.5), Low60: ptr(46.7), VsHigh60: ptr(-20.171), VsLow60: ptr(0),
		RangePos60: ptr(0), Change20: ptr(-8.0709), Change60: ptr(-19.6213), Change120: ptr(-24.0527), Change250: ptr(-17.0957),
	}
}

func pnjFixture() *Technical {
	return &Technical{
		Bars: 272, LastClose: 14.3,
		SMA20: ptr(12.5625), SMA50: ptr(14.909), SMA200: ptr(44.8714),
		VsSMA20: ptr(13.831), VsSMA50: ptr(-4.0848), VsSMA200: ptr(-68.131),
		RSI14: ptr(54.587), MACD: ptr(-0.45034), MACDSignal: ptr(-1.06008), MACDHistogram: ptr(0.60973),
		ATR14Pct: ptr(5.381), ADX14: ptr(47.631), PlusDI: ptr(35.72), MinusDI: ptr(29.162),
		BBWidthPct: ptr(33.82), BBWidthRank120: ptr(47.5),
		OBV20Pct: ptr(22.814), VolumeRatio20: ptr(1.205), AvgVolume20: ptr(8910135),
		High20: ptr(15.4), Low20: ptr(10.7), VsHigh20: ptr(-7.143), VsLow20: ptr(33.645),
		High60: ptr(34.4), Low60: ptr(10.7), VsHigh60: ptr(-58.43), VsLow60: ptr(33.645),
		RangePos60: ptr(15.19), Change20: ptr(3.623),
	}
}

// matched -1 means the count is not asserted (rejection rows only check the unsupported list).
func TestCheckEvidenceOnRealisticSentences(t *testing.T) {
	cases := []struct {
		tech        func() *Technical
		text        string
		matched     int
		unsupported []string
	}{
		// VCB: accepted.
		{vcbFixture, "- Giá đóng cửa 46.7 nằm dưới SMA20 (48.83), SMA50 (52.53) và SMA200 (57.68).", 4, nil},
		{vcbFixture, "- Giá thấp hơn SMA200 tới 19%, dưới SMA50 11.1%.", 2, nil},
		{vcbFixture, "- RSI14 ở mức 28.7, dưới ngưỡng 30, cho thấy giá đã giảm nhanh.", 1, nil},
		{vcbFixture, "- Khối lượng ròng 20 phiên là -40.0%: khối lượng nghiêng về phiên giảm.", 1, nil},
		{vcbFixture, "- Giá đã giảm 19.6% trong 60 phiên và 24.1% trong 120 phiên.", 2, nil},
		{vcbFixture, "- Trong 250 phiên, giá giảm 17.1%.", 1, nil},
		{vcbFixture, "- Change over 60 bars: -19.6%; over 120 bars: -24.1%.", 2, nil},
		{vcbFixture, "- The stock fell 8.1% over the last 20 bars.", 1, nil},
		{vcbFixture, "- ADX14 is 42.3, and -DI14 (36.2) is above +DI14 (12.4).", 3, nil},
		{vcbFixture, "- MACD (-1.575) nằm dưới đường tín hiệu (-1.54), histogram âm (-0.035).", 3, nil},
		{vcbFixture, "- Giá đang ở đúng đáy 60 phiên (46.7), thấp hơn đỉnh 60 phiên (58.5) 20.2%.", 3, nil},
		{vcbFixture, "- Khối lượng phiên cuối gấp 1.51 lần trung bình 20 phiên (3.83 triệu cổ phiếu).", 2, nil},
		{vcbFixture, "- Khối lượng trung bình 20 phiên là 3831420 cổ phiếu.", 1, nil},
		{vcbFixture, "- Điểm ngược chiều: RSI 28.7 cho thấy giá giảm nhanh, chưa cho biết hướng tiếp theo.", 1, nil},
		{vcbFixture, "- Dữ liệu 272 phiên đến ngày 2026-12-18, giá 46.7.", 1, nil},
		{vcbFixture, "- Giá thấp hơn 11.1% so với SMA50.", 1, nil},
		{vcbFixture, "- Price is 19.0% below SMA200 and RSI14 is 28.7.", 2, nil},
		{vcbFixture, "- ATR14 bằng 2.1% giá, độ rộng Bollinger 9.5%.", 2, nil},

		// PNJ: accepted.
		{pnjFixture, "- Giá cao hơn SMA20 13.8% nhưng vẫn thấp hơn SMA50 4.1%.", 2, nil},
		{pnjFixture, "- Giá tăng 3.6% trong 20 phiên, cao hơn đáy 20 phiên 33.6%.", 2, nil},
		{pnjFixture, "- Histogram MACD dương (0.61) dù MACD vẫn âm (-0.45).", 2, nil},
		{pnjFixture, "- RSI14 54.6 trên 50, khối lượng ròng +22.8%.", 2, nil},
		{pnjFixture, "- +DI14 (35.7) cao hơn -DI14 (29.2), ADX 47.6 trên ngưỡng 25.", 3, nil},
		{pnjFixture, "- Giá ở mức 15% của vùng 60 phiên, thấp hơn đỉnh 60 phiên 58.4%.", 2, nil},
		{pnjFixture, "- The close is 13.8% above SMA20 but 68.1% below SMA200.", 2, nil},

		// VCB: rejected (unsupported must be exactly these).
		{vcbFixture, "- Giá tăng 19.6% trong 60 phiên.", -1, []string{"19.6"}},
		{vcbFixture, "- Giá giảm 8.1% trong 60 phiên.", -1, []string{"8.1"}},
		{vcbFixture, "- RSI14 là 42.3.", -1, []string{"42.3"}},
		{vcbFixture, "- ADX14 là 28.7.", -1, []string{"28.7"}},
		{vcbFixture, "- Khối lượng ròng +40%.", -1, []string{"40"}},
		{vcbFixture, "- The close is 19.0% above SMA200.", -1, []string{"19.0"}},
		{vcbFixture, "- RSI 28.7 trên ngưỡng 30.", -1, []string{"30"}},
		{vcbFixture, "- Giá trên SMA50 11.1%.", -1, []string{"11.1"}},
		{vcbFixture, "- P/E 12.4, biên lợi nhuận 31.5%.", -1, []string{"12.4", "31.5"}},

		// PNJ: rejected.
		{pnjFixture, "- Giá thấp hơn SMA20 13.8%.", -1, []string{"13.8"}},
		{pnjFixture, "- Đáy 60 phiên là 34.4.", -1, []string{"34.4"}},
		{pnjFixture, "- Histogram MACD âm 0.61.", -1, []string{"0.61"}},

		// Counting rules.
		{vcbFixture, "- Giá giảm trong 20 phiên và 60 phiên, dưới SMA200 và RSI14 thấp.", 0, nil},
		{vcbFixture, "- Giá đóng cửa 46.7 và giá vẫn 46.7.", 1, nil},
		{func() *Technical { return &Technical{Bars: 5, LastClose: 46.7} }, "- Giá đóng cửa 46.7 và RSI14 là 28.7.", 1, []string{"28.7"}},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			got, bad := CheckEvidence(c.text, c.tech())
			if c.matched >= 0 && got != c.matched {
				t.Errorf("%q: matched %d, want %d (unsupported %v)", c.text, got, c.matched, bad)
			}
			if !slices.Equal(bad, c.unsupported) {
				t.Errorf("%q: unsupported %v, want %v", c.text, bad, c.unsupported)
			}
		})
	}
}

// richTechnical is realTechnical plus the later indicators (as the model sees them: -12.3, -8.0, 45.3,
// 20.12, 22.5, 3.1, -7.8, +5.2, -3.5, +1.0).
func richTechnical() *Technical {
	t := realTechnical()
	t.DrawdownMaxPct, t.DrawdownNowPct, t.AvgValue20 = ptr(-12.34), ptr(-8.04), ptr(45.28)
	t.Support, t.Resistance, t.VsSupport, t.VsResistance = ptr(20.1234), ptr(22.5), ptr(3.11), ptr(-7.78)
	t.VsIndex20, t.VsIndex60, t.VsIndex120 = ptr(5.24), ptr(-3.46), ptr(1.0)
	return t
}

func TestCheckEvidenceNewFacts(t *testing.T) {
	cases := []struct {
		text string
		ok   bool
	}{
		{"- Mức sụt giảm lớn nhất từ đỉnh là -12.3% trong 247 phiên.", true},
		{"- Giá hiện thấp hơn đỉnh 8.0%.", true},
		{"- Maximum drawdown is -12.3% and the close is 8.0% below the peak.", true},
		{"- Giá trị giao dịch trung bình 20 phiên đạt 45.3 tỷ đồng.", true},
		{"- Thanh khoản trung bình 20 phiên khoảng 45.3 tỷ đồng, tức 12.1 triệu cổ phiếu.", true},
		{"- Giá trị giao dịch bình quân 0.0453 nghìn tỷ đồng.", true},
		{"- Average trading value over 20 bars is about 45.3 billion VND.", true},
		{"- Đường hỗ trợ ở 20.12, giá cao hơn 3.1%.", true},
		{"- Kháng cự ở 22.5, giá thấp hơn 7.8% so với kháng cự.", true},
		{"- The close is 3.1% above support (20.12) and 7.8% below resistance (22.5).", true},
		{"- So với VN-Index, giá mạnh hơn 5.2 điểm phần trăm trong 20 phiên.", true},
		{"- Trong 60 phiên, cổ phiếu yếu hơn VN-Index 3.5 điểm %.", true},
		{"- Cổ phiếu mạnh hơn 5.2 điểm % so với VN-Index trong 20 phiên.", true},
		{"- Over 20 bars the stock outperformed VN-Index by 5.2 percentage points.", true},
		{"- The stock was weaker than VN-Index by 3.5 points over 60 bars.", true},
		{"- Giá đóng cửa 20,750 đồng, SMA20 là 20,860 đồng.", true},
		{"- Giá đóng cửa 20.750 đồng.", true},

		{"- Cổ phiếu yếu hơn VN-Index 5.2 điểm.", false},                         // the fact is positive
		{"- The stock outperformed VN-Index by 3.5 points over 60 bars.", false}, // the fact is negative
		{"- Trong 60 phiên, giá mạnh hơn VN-Index 5.2 điểm.", false},             // 5.2 is the 20-bar figure
		{"- Giá trị giao dịch bình quân 12.1 tỷ.", false},                        // 12.1 is the volume in millions
		{"- Khối lượng trung bình 45.3 triệu cổ phiếu.", false},                  // a million never reads as trading value
		{"- Hỗ trợ ở 22.5.", false},                                              // the resistance value
		{"- SMA20 là 45.3.", false},
		{"- Mức sụt giảm lớn nhất là 3.1%.", false},
		{"- Giá đóng cửa 20,700 đồng.", false},
	}
	for _, c := range cases {
		if _, bad := CheckEvidence(c.text, richTechnical()); (len(bad) == 0) != c.ok {
			t.Errorf("%q: unsupported %v, want ok=%v", c.text, bad, c.ok)
		}
	}
}

func TestVietnameseThousandsDotIsReadTwoWays(t *testing.T) {
	tech := &Technical{Bars: 100, LastClose: 20, AvgVolume20: ptr(911500)}
	if _, bad := CheckEvidence("- Khối lượng trung bình 20 phiên là 911.500 cổ phiếu.", tech); len(bad) != 0 {
		t.Fatalf("911.500 shares: %v", bad)
	}
	if _, bad := CheckEvidence("- RSI14 là 911.500.", tech); len(bad) != 1 {
		t.Fatalf("a number that is neither: %v", bad)
	}
}
