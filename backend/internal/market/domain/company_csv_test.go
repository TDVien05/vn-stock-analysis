package domain

import (
	"fmt"
	"strings"
	"testing"
)

const viHeader = "Mã;Ngành;Số cổ phiếu lưu hành;Ban lãnh đạo;Cổ đông lớn\n"

func codes(bad []CompanyRowError) []string {
	var out []string
	for _, b := range bad {
		out = append(out, fmt.Sprintf("%d:%s", b.Line, b.Code))
	}
	return out
}

func parse(t *testing.T, in string) ([]CompanyRow, []string) {
	t.Helper()
	rows, bad, err := ParseCompanyCSV([]byte(in))
	if err != nil {
		t.Fatalf("file error: %v", err)
	}
	return rows, codes(bad)
}

func TestParseCompanyHappyPathVietnamese(t *testing.T) {
	in := "\xEF\xBB\xBF" + viHeader +
		"zzz1;Ngành A;1.500.000;\"Nguyễn Văn A - Chủ tịch HĐQT; Trần B - Phó - Tổng giám đốc\";\"Công ty X: 12,5%; Cá nhân Y: 5\"\n" +
		"ZZZ2;;;;\"Quỹ Z: 7.25\"\n"
	rows, bad := parse(t, in)
	if len(bad) != 0 || len(rows) != 2 {
		t.Fatalf("%v %d", bad, len(rows))
	}
	a := rows[0].Company
	if a.Symbol != "ZZZ1" || *a.Sector != "Ngành A" || *a.SharesOutstanding != 1500000 || len(a.Leaders) != 2 ||
		a.Leaders[1] != (Leader{"Trần B", "Phó - Tổng giám đốc"}) || a.Leaders[0].Position != "Chủ tịch HĐQT" {
		t.Fatalf("%+v", a)
	}
	if a.Shareholders[0] != (Shareholder{"Công ty X", 12.5}) || a.Shareholders[1].Percent != 5 {
		t.Fatalf("%+v", a.Shareholders)
	}
	b := rows[1].Company
	if b.Sector != nil || b.SharesOutstanding != nil || len(b.Leaders) != 0 || b.Leaders == nil || b.Shareholders[0].Percent != 7.25 {
		t.Fatalf("empty cells must mean unknown: %+v", b)
	}
	if rows[0].Line != 2 || rows[1].Line != 3 {
		t.Fatalf("lines %d %d", rows[0].Line, rows[1].Line)
	}
}

func TestParseCompanyEnglishCommaHeader(t *testing.T) {
	in := " Symbol ,SECTOR,shares_outstanding,leaders,shareholders\nZZZ1,Sector,1000,,\n"
	rows, bad := parse(t, in)
	if len(bad) != 0 || len(rows) != 1 || *rows[0].Company.SharesOutstanding != 1000 {
		t.Fatalf("%v %+v", bad, rows)
	}
	// NFC: a decomposed Vietnamese header still matches.
	nfd := "M\u0061\u0303;Ng\u0061\u0300nh;Số cổ phiếu lưu hành;Ban lãnh đạo;Cổ đông lớn\nZZZ1;A;;;\n"
	if rows, bad := parse(t, nfd); len(rows) != 1 || len(bad) != 0 {
		t.Fatalf("NFD header: %v %v", rows, bad)
	}
}

func TestParseCompanyFileErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		in  string
		err error
	}{
		"wrong header":   {"symbol,sector\nZZZ1,A\n", ErrImportHeader},
		"wrong order":    {"sector,symbol,shares_outstanding,leaders,shareholders\n", ErrImportHeader},
		"empty":          {"", ErrImportUnreadable},
		"nul":            {viHeader + "ZZZ1;A\x00;;;\n", ErrImportUnreadable},
		"invalid utf8":   {viHeader + "ZZZ1;\xff;;;\n", ErrImportUnreadable},
		"too many rows":  {viHeader + strings.Repeat("ZZZ1;A;;;\n", MaxCompanyRows+1), ErrImportTooManyRows},
		"header only ok": {viHeader, nil},
	} {
		_, _, err := ParseCompanyCSV([]byte(tc.in))
		if err != tc.err {
			t.Errorf("%s: %v", name, err)
		}
	}
	exactly := viHeader
	for i := 0; i < MaxCompanyRows; i++ {
		exactly += fmt.Sprintf("S%d;A;;;\n", i)
	}
	if rows, bad := parse(t, exactly); len(rows) != MaxCompanyRows || len(bad) != 0 {
		t.Fatalf("3000 rows must pass: %d %v", len(rows), bad)
	}
}

func TestParseCompanyRowErrors(t *testing.T) {
	long := func(n int) string { return strings.Repeat("đ", n) }
	many := func(f string) string {
		var p []string
		for i := 0; i < 21; i++ {
			p = append(p, fmt.Sprintf(f, i))
		}
		return strings.Join(p, "; ")
	}
	in := viHeader +
		"ZZZ1;A;;;\n" + // 2 ok
		"ZZZ1;B;;;\n" + // 3 duplicate
		"zzz 2;A;;;\n" + // 4 invalid symbol
		"ZZZ3;;;;\n" + // 5 only the symbol
		"ZZZ4;" + long(81) + ";;;\n" + // 6 sector too long
		"ZZZ5;;1.5;;\n" + // 7 shares
		"ZZZ6;;0;;\n" + // 8 shares zero
		"ZZZ7;;;Chỉ tên;\n" + // 9 no position
		"ZZZ8;;;\"" + many("N%d - P") + "\";\n" + // 10 21 people
		"ZZZ9;;;;Không phần trăm\n" + // 11 no colon
		"ZZY1;;;;A: 100,5\n" + // 12 over 100
		"ZZY2;;;;A: 0\n" + // 13 zero
		"ZZY3;;;;\"A: 60; B: 40,02\"\n" + // 14 total 100.02
		"ZZY4;;;;\"A: 60; B: 40,01\"\n" + // 15 total 100.01 ok
		"ZZY5;;;;" + "\"" + many("N%d: 1") + "\"\n" + // 16 21 holders
		"ZZY6;;;" + long(121) + " - P;\n" + // 17 name too long
		"ZZY7;;;N - " + long(81) + ";\n" + // 18 position too long
		"ZZY8;A;;;;extra\n" + // 19 extra column
		"ZZY9;;;;A: 1e2\n" // 20 exponent
	rows, bad := parse(t, in)
	want := []string{"3:duplicate_symbol", "4:invalid_symbol", "5:empty_row", "6:invalid_sector", "7:invalid_shares", "8:invalid_shares",
		"9:invalid_leaders", "10:invalid_leaders", "11:invalid_shareholders", "12:invalid_shareholders", "13:invalid_shareholders",
		"14:invalid_shareholders", "16:invalid_shareholders", "17:invalid_leaders", "18:invalid_leaders", "19:too_many_columns",
		"20:invalid_shareholders"}
	if strings.Join(bad, ",") != strings.Join(want, ",") {
		t.Fatalf("\n got %v\nwant %v", bad, want)
	}
	if len(rows) != 2 || rows[0].Company.Symbol != "ZZZ1" || rows[1].Company.Symbol != "ZZY4" {
		t.Fatalf("%+v", rows)
	}
}

func TestParseCompanyFormulaEscapeAndBlankLines(t *testing.T) {
	in := viHeader + "\n;;;;\nZZZ1;'=Ngành;;\"'-Tên - Chức vụ\";\n"
	rows, bad := parse(t, in)
	if len(bad) != 0 || len(rows) != 1 || *rows[0].Company.Sector != "=Ngành" || rows[0].Company.Leaders[0].Name != "-Tên" {
		t.Fatalf("%v %+v", bad, rows)
	}
}

func TestCompanyTemplate(t *testing.T) {
	vi, en := string(CompanyTemplate("vi")), string(CompanyTemplate("en"))
	if vi != "\xEF\xBB\xBFMã;Ngành;Số cổ phiếu lưu hành;Ban lãnh đạo;Cổ đông lớn\n" ||
		en != "\xEF\xBB\xBFsymbol,sector,shares_outstanding,leaders,shareholders\n" {
		t.Fatalf("%q %q", vi, en)
	}
	for _, f := range []string{vi, en} { // the template reads back as an empty, valid file
		if rows, bad, err := ParseCompanyCSV([]byte(f)); err != nil || len(rows) != 0 || len(bad) != 0 {
			t.Fatalf("%v", err)
		}
	}
}

func TestMarketCap(t *testing.T) {
	s, p := int64(1000), 25.5
	if v := MarketCap(&s, &p); v == nil || *v != 25_500_000 {
		t.Fatalf("%v", v)
	}
	zero := 0.0
	if MarketCap(nil, &p) != nil || MarketCap(&s, nil) != nil || MarketCap(&s, &zero) != nil {
		t.Fatal("unknown input must give unknown cap")
	}
}

func TestParseCompanyAcceptsWhatExcelSaves(t *testing.T) {
	// A trailing empty column, line breaks inside a cell (Alt+Enter) and a sector typed in decomposed Unicode.
	in := strings.TrimRight(viHeader, "\n") + ";\n" +
		"ZZZ1;Nga\u0300nh A;;\"A - Chủ tịch\nB - TGĐ\";\"X: 10%\r\nY: 5%\";\n"
	rows, bad := parse(t, in)
	if len(bad) != 0 || len(rows) != 1 {
		t.Fatalf("%v %d", bad, len(rows))
	}
	c := rows[0].Company
	if *c.Sector != "Ngành A" {
		t.Fatalf("sector %q", *c.Sector)
	}
	if len(c.Leaders) != 2 || c.Leaders[1] != (Leader{"B", "TGĐ"}) || len(c.Shareholders) != 2 || c.Shareholders[0].Percent != 10 {
		t.Fatalf("%+v", c)
	}
}
