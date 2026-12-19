package domain

import (
	"testing"
	"time"
)

func day(y int, m time.Month, d int, o, h, l, c float64, v int64) Candle {
	return Candle{Time: time.Date(y, m, d, 0, 0, 0, 0, VNZone), Open: o, High: h, Low: l, Close: c, Volume: v}
}

func TestAggregateMonthsInVietnamTime(t *testing.T) {
	// 17:00 UTC on 31 Jan is already 1 Feb in Vietnam; input is unsorted and has a duplicate day.
	late := Candle{Time: time.Date(2026, 1, 31, 17, 0, 0, 0, time.UTC), Open: 5, High: 9, Low: 4, Close: 8, Volume: 7}
	in := []Candle{
		day(2026, 1, 6, 10, 12, 9, 11, 100),
		late,
		day(2026, 1, 5, 1, 1, 1, 1, 1), // replaced by the later 5 Jan bar below
		day(2026, 1, 5, 9, 10, 8, 10, 50),
		day(2026, 1, 7, 11, 15, 10, 14, 200),
	}
	got := Aggregate(in, "1M")
	if len(got) != 2 {
		t.Fatalf("want 2 months, got %+v", got)
	}
	jan := got[0]
	if !jan.Time.Equal(in[3].Time) || jan.Open != 9 || jan.High != 15 || jan.Low != 8 || jan.Close != 14 || jan.Volume != 350 {
		t.Fatalf("january %+v", jan)
	}
	if feb := got[1]; !feb.Time.Equal(late.Time) || feb.Open != 5 || feb.Volume != 7 {
		t.Fatalf("february %+v", feb)
	}
}

func TestAggregateYearsFromDaysAndFromMonths(t *testing.T) {
	days := []Candle{
		day(2025, 12, 31, 1, 5, 1, 4, 10),
		day(2026, 1, 2, 4, 9, 3, 8, 20),
		day(2026, 6, 1, 8, 20, 2, 6, 30),
	}
	years := Aggregate(days, "1Y")
	if len(years) != 2 || years[1].Open != 4 || years[1].High != 20 || years[1].Low != 2 || years[1].Close != 6 || years[1].Volume != 50 {
		t.Fatalf("%+v", years)
	}
	if !years[1].Time.Equal(days[1].Time) {
		t.Fatalf("year starts at its first bar, got %s", years[1].Time)
	}
	fromMonths := Aggregate(Aggregate(days, "1M"), "1Y")
	if len(fromMonths) != 2 || fromMonths[1] != years[1] {
		t.Fatalf("months to years %+v want %+v", fromMonths, years)
	}
}

func TestAggregateRejectsOtherResolutions(t *testing.T) {
	if Aggregate([]Candle{day(2026, 1, 2, 1, 1, 1, 1, 1)}, "1D") != nil {
		t.Fatal("only 1M and 1Y are aggregated")
	}
}

func TestResolutionsKeepDNSEPathClean(t *testing.T) {
	for _, r := range []string{"1M", "1Y"} {
		if !ValidResolution(r) || DNSEResolution(r) {
			t.Fatalf("%s must be valid for the API only", r)
		}
	}
	if !DNSEResolution("1W") || !ValidResolution("1D") || ValidResolution("1X") {
		t.Fatal("existing resolutions changed")
	}
}
