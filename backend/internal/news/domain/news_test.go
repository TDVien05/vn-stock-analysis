package domain

import (
	"testing"
	"time"
)

func TestCleanText(t *testing.T) {
	got := CleanText("# Hòa Phát ([HPG](https://x.vn/HPG))  **lãi**\n lớn", 0)
	if want := "Hòa Phát (HPG) lãi lớn"; got != want {
		t.Fatalf("CleanText = %q, want %q", got, want)
	}
	if got := CleanText("abcdef", 3); got != "abc…" {
		t.Fatalf("cap: %q", got)
	}
}

func TestParseDate(t *testing.T) {
	at, text := ParseDate("2026-11-17T14:35:00Z")
	if at == nil || text != "" || !at.Equal(time.Date(2026, 11, 17, 14, 35, 0, 0, time.UTC)) {
		t.Fatalf("rfc3339: %v %q", at, text)
	}
	for _, s := range []string{"2 giờ trước", "18 thg 11, 2026"} {
		at, text := ParseDate(s)
		if at != nil || text != s {
			t.Fatalf("%q: %v %q", s, at, text)
		}
	}
}

func TestSafeURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://cafef.vn/a.chn":   true,
		"http://cafef.vn/a":        true,
		"javascript:alert(1)":      false,
		"/relative":                false,
		"https://user:p@evil.com/": false,
		"ftp://x.vn/":              false,
	} {
		if _, got := SafeURL(raw); got != ok {
			t.Errorf("SafeURL(%q) = %v, want %v", raw, got, ok)
		}
	}
}

func TestTidyOrdersDedupesAndCaps(t *testing.T) {
	d1 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	got := Tidy([]Article{
		{URL: "https://a.vn/tag", Title: "Tag page", DateText: "2 giờ trước"},
		{URL: "https://a.vn/old", Title: "Old", PublishedAt: &d1},
		{URL: "javascript:x", Title: "Bad"},
		{URL: "https://a.vn/new", Title: "New", PublishedAt: &d2},
		{URL: "https://a.vn/new", Title: "Duplicate", PublishedAt: &d2},
		{URL: "https://a.vn/notitle", Title: "  "},
	}, 10)
	var urls []string
	for _, a := range got {
		urls = append(urls, a.URL)
	}
	want := []string{"https://a.vn/new", "https://a.vn/old", "https://a.vn/tag"}
	if len(urls) != len(want) {
		t.Fatalf("Tidy = %v, want %v", urls, want)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Fatalf("Tidy = %v, want %v", urls, want)
		}
	}
	if n := len(Tidy(got, 2)); n != 2 {
		t.Fatalf("cap: %d", n)
	}
}

func TestNormalize(t *testing.T) {
	if s, err := NormalizeSymbol(" fpt "); err != nil || s != "FPT" {
		t.Fatalf("NormalizeSymbol: %q %v", s, err)
	}
	if _, err := NormalizeSymbol("FPT;DROP"); err != ErrInvalidSymbol {
		t.Fatalf("want ErrInvalidSymbol, got %v", err)
	}
	if NormalizeLocale("en") != "en" || NormalizeLocale("fr") != "vi" {
		t.Fatal("NormalizeLocale")
	}
}

func TestArticleBody(t *testing.T) {
	page := "Bảng giá điện tử\n* CHỨNG KHOÁN\n* BẤT ĐỘNG SẢN\n\n# Niềm vui của FPT\n\nSau chuỗi dài..."
	if got := ArticleBody(page); got != "# Niềm vui của FPT\n\nSau chuỗi dài..." {
		t.Fatalf("ArticleBody = %q", got)
	}
	if got := ArticleBody("no heading here"); got != "no heading here" {
		t.Fatalf("kept whole: %q", got)
	}
}
