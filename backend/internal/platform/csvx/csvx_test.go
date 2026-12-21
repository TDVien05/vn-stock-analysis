package csvx

import "testing"

func TestParseAmount(t *testing.T) {
	ok := map[string]int64{"47600": 47600, "47.600": 47600, "47,600": 47600, "47 600": 47600, " 5 ": 5, "1.234.567": 1234567}
	for in, want := range ok {
		if got, good := ParseAmount(in); !good || got != want {
			t.Errorf("%q: got %d %v", in, got, good)
		}
	}
	for _, in := range []string{"", "47.6", "1.2345", "-5", "1.23", "01.000", "a", "1..000", "1.000,5"} {
		if _, good := ParseAmount(in); good {
			t.Errorf("%q should fail", in)
		}
	}
}

func TestEscapeRoundTrip(t *testing.T) {
	for _, s := range []string{"=1+1", "+x", "-x", "@a", "'=x", "plain", "", "'plain", "'"} {
		if got := UnescapeText(EscapeText(s)); got != s {
			t.Errorf("%q round trip gave %q", s, got)
		}
	}
	if EscapeText("=1") != "'=1" || EscapeText("ok") != "ok" {
		t.Error("escape")
	}
}

func TestDetectDelimiter(t *testing.T) {
	cases := map[string]rune{"a;b;c\n1,2,3": ';', "a,b,c": ',', "a\tb\tc": '\t', "\n\na;b": ';', "abc": ','}
	for in, want := range cases {
		if got := DetectDelimiter([]byte(in)); got != want {
			t.Errorf("%q: got %q", in, got)
		}
	}
}

func TestStripBOM(t *testing.T) {
	if string(StripBOM([]byte(BOM+"x"))) != "x" || string(StripBOM([]byte("x"))) != "x" {
		t.Error("bom")
	}
}
