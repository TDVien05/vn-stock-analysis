package domain

import "testing"

func TestRankPutsCompanyEventsAboutTheSymbolFirst(t *testing.T) {
	list := []Article{
		{URL: "recap", Title: "VN-Index mất mốc 1.700 điểm", Snippet: "FPT dẫn đầu thanh khoản"},
		{URL: "other", Title: "CEO PNJ thừa nhận sai lầm", Snippet: "tình hình tài chính khẩn cấp"},
		{URL: "flows", Title: "Cổ phiếu FPT dò đáy, khối ngoại bán ròng 12 phiên"},
		{URL: "dividend", Title: "FPT chốt quyền tạm ứng cổ tức 1.000 đồng/cp"},
		{URL: "story", Title: "AI mở thêm nguồn thu cho FPT"},
	}
	got := Rank(list, "FPT", "", 0)
	want := []string{"dividend", "flows", "story", "recap", "other"}
	for i, a := range got {
		if a.URL != want[i] {
			t.Fatalf("order %v, want %v", urls(got), want)
		}
	}
	if len(Rank(list, "FPT", "", 2)) != 2 {
		t.Fatal("max caps the list")
	}
}

func TestRankMatchesTheSymbolAsAWord(t *testing.T) {
	list := []Article{{URL: "a", Title: "FPTS báo lãi"}, {URL: "b", Title: "Lợi nhuận của Tập đoàn FPT"}}
	if got := Rank(list, "FPT", "", 0); got[0].URL != "b" {
		t.Fatalf("FPTS is not FPT: %v", urls(got))
	}
	if got := Rank([]Article{{URL: "a", Title: "Doanh thu tăng"}, {URL: "b", Title: "Hòa Phát báo lãi quý 3"}}, "HPG", "Hòa Phát", 0); got[0].URL != "b" {
		t.Fatal("the company name counts as a mention")
	}
}

func urls(l []Article) []string {
	out := make([]string, len(l))
	for i, a := range l {
		out[i] = a.URL
	}
	return out
}

func TestMentions(t *testing.T) {
	for _, c := range []struct {
		text, symbol, company string
		want                  bool
	}{
		{"FPT báo lãi", "FPT", "", true},
		{"Cổ phiếu FPT, tăng", "FPT", "", true},
		{"FPTX báo lãi", "FPT", "", false},
		{"Tập đoàn FPT", "FPT", "Tập đoàn FPT", true},
		{"Hòa Phát báo lãi", "HPG", "hòa phát", true},
		{"Ngân hàng báo lãi", "HPG", "hòa phát", false},
		{"anything", "HPG", "", false},
	} {
		if got := Mentions(c.text, c.symbol, c.company); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
