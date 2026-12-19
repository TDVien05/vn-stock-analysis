package domain

import "time"

// EOD is the end-of-day summary of one listed symbol, gathered by the worker's sweep after the close.
// Prices are in thousand VND like the market cache.
type EOD struct {
	Symbol     string  `json:"symbol"`
	Day        string  `json:"day"` // trade day of the last bar (YYYY-MM-DD, Vietnam time); "" = no bars
	Close      float64 `json:"close"`
	PrevClose  float64 `json:"prevClose"` // 0 = unknown
	Volume     int64   `json:"volume"`
	AvgValue20 float64 `json:"avgValue20"` // VND: mean of Close*Volume*1000 over the last 20 bars; 0 when fewer
	ScannedFor string  `json:"scannedFor"` // the target day this scan was made for
}

// EODValueBars is how many bars the average traded value needs.
const EODValueBars = 20

// SummarizeEOD condenses ascending daily candles. Bars after scannedFor and bars without a close are ignored.
func SummarizeEOD(symbol, scannedFor string, candles []Candle) EOD {
	e := EOD{Symbol: symbol, ScannedFor: scannedFor}
	var bars []Candle
	var days []string
	for _, c := range candles {
		d := c.Time.In(VNZone).Format("2006-01-02")
		if c.Close <= 0 || d > scannedFor {
			continue
		}
		bars, days = append(bars, c), append(days, d)
	}
	n := len(bars)
	if n == 0 {
		return e
	}
	e.Day, e.Close, e.Volume = days[n-1], bars[n-1].Close, bars[n-1].Volume
	if n >= 2 {
		e.PrevClose = bars[n-2].Close
	}
	if n >= EODValueBars {
		sum := 0.0
		for _, c := range bars[n-EODValueBars:] {
			sum += c.Close * float64(c.Volume) * 1000
		}
		e.AvgValue20 = sum / EODValueBars
	}
	return e
}

// EODAllowed says whether the sweep may call the provider now: never while the market trades, and never
// on a working day from 08:00 to 15:30 Vietnam time (before the open and just after the close).
func EODAllowed(now time.Time, trading, workingDay bool) bool {
	if trading {
		return false
	}
	if !workingDay {
		return true
	}
	t := now.In(VNZone)
	m := t.Hour()*60 + t.Minute()
	return m < 8*60 || m >= 15*60+30
}
