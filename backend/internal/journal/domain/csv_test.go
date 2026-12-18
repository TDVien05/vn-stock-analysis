package domain

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var csvToday = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

const head = "date,symbol,side,price,quantity\n"

func TestParseCSVRows(t *testing.T) {
	for _, c := range []struct {
		name, in string
		want     string // Fingerprint of the single row, or the row error code
	}{
		{"iso", head + "2026-03-02,hpg,buy,25000,100", "2026-03-02|HPG|buy|25000|100|0|0|-|-||[]|\"\"|\"\""},
		{"vn date one digit", head + "2/3/2026,HPG,buy,25000,100", "2026-03-02|HPG|buy|25000|100|0|0|-|-||[]|\"\"|\"\""},
		{"vn date two digits", head + "02/03/2026,HPG,buy,25000,100", "2026-03-02|HPG|buy|25000|100|0|0|-|-||[]|\"\"|\"\""},
		{"side vi upper", head + "2026-03-02,HPG,BÁN,25000,100", "2026-03-02|HPG|sell|25000|100|0|0|-|-||[]|\"\"|\"\""},
		{"dot groups", head + "2026-03-02,HPG,mua,47.600,1.000", "2026-03-02|HPG|buy|47600|1000|0|0|-|-||[]|\"\"|\"\""},
		{"comma groups", "date;symbol;side;price;quantity\n2026-03-02;HPG;buy;47,600;1,000", "2026-03-02|HPG|buy|47600|1000|0|0|-|-||[]|\"\"|\"\""},
		{"space groups", "date;symbol;side;price;quantity\n2026-03-02;HPG;buy;47 600;1 000", "2026-03-02|HPG|buy|47600|1000|0|0|-|-||[]|\"\"|\"\""},
		{"nbsp groups", "date;symbol;side;price;quantity\n2026-03-02;HPG;buy;47\u00a0600;100", "2026-03-02|HPG|buy|47600|100|0|0|-|-||[]|\"\"|\"\""},
		{"decimal price", head + "2026-03-02,HPG,buy,47.6,100", "invalid_price"},
		{"bad group", head + "2026-03-02,HPG,buy,47.60,100", "invalid_price"},
		{"too many digits first group", head + "2026-03-02,HPG,buy,1234.567,100", "invalid_price"},
		{"mixed separators", "date;symbol;side;price;quantity\n2026-03-02;HPG;buy;1.234,567;100", "invalid_price"},
		{"leading zero group", head + "2026-03-02,HPG,buy,0.600,100", "invalid_price"},
		{"negative qty", head + "2026-03-02,HPG,buy,25000,-5", "invalid_quantity"},
		{"blank price", head + "2026-03-02,HPG,buy,,5", "invalid_price"},
		{"zero qty", head + "2026-03-02,HPG,buy,25000,0", "invalid_quantity"},
		{"bad date", head + "2026-02-30,HPG,buy,25000,5", "invalid_date"},
		{"bad date format", head + "03-02-2026,HPG,buy,25000,5", "invalid_date"},
		{"old date", head + "1999-01-01,HPG,buy,25000,5", "invalid_date"},
		{"future", head + "2026-06-02,HPG,buy,25000,5", "future_date"},
		{"side", head + "2026-03-02,HPG,hold,25000,5", "invalid_side"},
		{"symbol", head + "2026-03-02,H P,buy,25000,5", "invalid_symbol"},
		{"price too low", head + "2026-03-02,HPG,buy,47,5", "invalid_price"},
		{"free shares", head + "2026-03-02,HPG,buy,0,5", "2026-03-02|HPG|buy|0|5|0|0|-|-||[]|\"\"|\"\""},
		{"free sale", head + "2026-03-02,HPG,sell,0,5", "invalid_price"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows, bad, err := ParseCSV([]byte(c.in), csvToday)
			require.NoError(t, err)
			if len(rows) == 1 {
				assert.Equal(t, c.want, rows[0].Trade.Fingerprint())
				assert.Equal(t, 2, rows[0].Line)
				return
			}
			require.Len(t, bad, 1)
			assert.Equal(t, c.want, bad[0].Code)
			assert.Equal(t, 2, bad[0].Line)
		})
	}
}

func TestParseCSVFileShape(t *testing.T) {
	// BOM, CRLF, columns in any order and case, unknown columns, blank lines, tab delimiter.
	in := "\xEF\xBB\xBFQuantity\tPRICE\tnote\tSide\tSymbol\tDate\r\n\r\n100\t25.000\tx\tBUY\thpg\t2026-03-02\r\n\t\t\t\t\t\r\n5\t26000\ty\tsell\thpg\t2026-03-03\r\n"
	rows, bad, err := ParseCSV([]byte(in), csvToday)
	require.NoError(t, err)
	assert.Empty(t, bad)
	require.Len(t, rows, 2)
	assert.Equal(t, 3, rows[0].Line)
	assert.Equal(t, 5, rows[1].Line)
	assert.Equal(t, int64(25000), rows[0].Trade.Price)
	assert.Equal(t, Sell, rows[1].Trade.Side)

	_, _, err = ParseCSV([]byte("date,symbol,side,price\n"), csvToday)
	assert.ErrorIs(t, err, ErrImportHeader)
	_, _, err = ParseCSV([]byte("date,date,symbol,side,price,quantity\n"), csvToday)
	assert.ErrorIs(t, err, ErrImportHeader)
	_, _, err = ParseCSV([]byte(""), csvToday)
	assert.ErrorIs(t, err, ErrImportUnreadable)
	_, _, err = ParseCSV([]byte(head+"2026-03-02,\xff\xfe,buy,25000,1"), csvToday)
	assert.ErrorIs(t, err, ErrImportUnreadable)
	_, _, err = ParseCSV([]byte(head+"2026-03-02,\"HPG,buy,25000,1"), csvToday)
	assert.ErrorIs(t, err, ErrImportUnreadable)

	rows, bad, err = ParseCSV([]byte(head), csvToday)
	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.Empty(t, bad)
}

func TestParseCSVText(t *testing.T) {
	in := "date;symbol;side;price;quantity;fee;tax;take_profit;stop_loss;emotion;tags;reason;review\n" +
		"2026-03-02;HPG;buy;25000;100;1.000;;30.000;22000;FOMO;\"swing, Swing,  trend\";\"'=cmd|x\";\"'@a\nb\"\n"
	rows, bad, err := ParseCSV([]byte(in), csvToday)
	require.NoError(t, err)
	require.Empty(t, bad)
	tr := rows[0].Trade
	assert.Equal(t, int64(1000), tr.Fee)
	assert.Equal(t, int64(0), tr.Tax)
	assert.Equal(t, int64(30000), *tr.TakeProfit)
	assert.Equal(t, int64(22000), *tr.StopLoss)
	assert.Equal(t, "fomo", tr.Emotion)
	assert.Equal(t, []string{"swing", "trend"}, tr.Tags)
	assert.Equal(t, "=cmd|x", tr.Reason)
	assert.Equal(t, "@a\nb", tr.Review)

	for name, row := range map[string]string{
		"emotion":    "2026-03-02;HPG;buy;25000;1;;;;;panic;;;",
		"fee":        "2026-03-02;HPG;buy;25000;1;1.5;;;;;;;",
		"stop":       "2026-03-02;HPG;buy;25000;1;;;;50;;;;",
		"reason":     "2026-03-02;HPG;buy;25000;1;;;;;;;" + strings.Repeat("x", 2001) + ";",
		"many tags":  "2026-03-02;HPG;buy;25000;1;;;;;;a,b,c,d,e,f,g,h,i,j,k;;",
		"tag length": "2026-03-02;HPG;buy;25000;1;;;;;;" + strings.Repeat("t", 31) + ";;",
	} {
		_, bad, err := ParseCSV([]byte("date;symbol;side;price;quantity;fee;tax;take_profit;stop_loss;emotion;tags;reason;review\n"+row+"\n"), csvToday)
		require.NoError(t, err, name)
		require.Len(t, bad, 1, name)
	}
}

func p(v int64) *int64 { return &v }

func TestWriteCSVRoundTrip(t *testing.T) {
	d := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	trades := []Trade{
		{Date: d, Symbol: "HPG", Side: Buy, Price: 25000, Quantity: 100, Fee: 1000, Tax: 0, TakeProfit: p(30000), StopLoss: p(22000),
			Emotion: "calm", Tags: []string{"swing", "-5% rule"}, Reason: `he said "buy"; then, "go"` + "\nline two", Review: "=1+1"},
		{Date: d.AddDate(0, 0, 1), Symbol: "VNM", Side: Buy, Price: 0, Quantity: 5, Reason: "+cmd", Review: "'=already quoted"},
		{Date: d.AddDate(0, 0, 2), Symbol: "HPG", Side: Sell, Price: 26000, Quantity: 50, Fee: 10, Tax: 5, Reason: "@x", Review: "'plain"},
		{Date: d.AddDate(0, 0, 3), Symbol: "FPT", Side: Buy, Price: 100000, Quantity: 1, Reason: "tên Việt có dấu, ; và \" "},
	}
	for _, comma := range []rune{';', ','} {
		var b bytes.Buffer
		require.NoError(t, WriteCSV(&b, trades, comma))
		out := b.String()
		require.True(t, strings.HasPrefix(out, "\xEF\xBB\xBFdate"+string(comma)+"symbol"))
		assert.Contains(t, out, "'=1+1", "formula cells get an apostrophe")
		assert.Contains(t, out, "'+cmd")
		assert.Contains(t, out, "'@x")
		assert.Contains(t, out, "''=already quoted")

		rows, bad, err := ParseCSV(b.Bytes(), csvToday)
		require.NoError(t, err)
		require.Empty(t, bad)
		require.Len(t, rows, len(trades))
		for i, tr := range trades {
			want := tr
			want.Normalize()
			assert.Equal(t, want.Fingerprint(), rows[i].Trade.Fingerprint(), "row %d", i)
		}
	}
}
