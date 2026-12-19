package http

import (
	"time"

	"stock-analysis/backend/internal/insight/domain"
)

// technicalDTO mirrors domain.Technical; a null value could not be computed from the bars available.
type technicalDTO struct {
	Bars           int      `json:"bars"`
	LastDate       string   `json:"lastDate"`
	LastClose      float64  `json:"lastClose"`
	SMA20          *float64 `json:"sma20"`
	SMA50          *float64 `json:"sma50"`
	SMA200         *float64 `json:"sma200"`
	VsSMA20        *float64 `json:"vsSma20"`
	VsSMA50        *float64 `json:"vsSma50"`
	VsSMA200       *float64 `json:"vsSma200"`
	RSI14          *float64 `json:"rsi14"`
	MACD           *float64 `json:"macd"`
	MACDSignal     *float64 `json:"macdSignal"`
	MACDHistogram  *float64 `json:"macdHistogram"`
	ATR14Pct       *float64 `json:"atr14Pct"`
	ADX14          *float64 `json:"adx14"`
	PlusDI         *float64 `json:"plusDi"`
	MinusDI        *float64 `json:"minusDi"`
	BBUpper        *float64 `json:"bbUpper"`
	BBLower        *float64 `json:"bbLower"`
	BBWidthPct     *float64 `json:"bbWidthPct"`
	BBWidthRank120 *float64 `json:"bbWidthRank120"`
	OBV20Pct       *float64 `json:"obv20Pct"`
	VolumeRatio20  *float64 `json:"volumeRatio20"`
	AvgVolume20    *float64 `json:"avgVolume20"`
	High20         *float64 `json:"high20"`
	Low20          *float64 `json:"low20"`
	VsHigh20       *float64 `json:"vsHigh20"`
	VsLow20        *float64 `json:"vsLow20"`
	High60         *float64 `json:"high60"`
	Low60          *float64 `json:"low60"`
	VsHigh60       *float64 `json:"vsHigh60"`
	VsLow60        *float64 `json:"vsLow60"`
	RangePos60     *float64 `json:"rangePos60"`
	Change20       *float64 `json:"change20"`
	Change60       *float64 `json:"change60"`
	Change120      *float64 `json:"change120"`
	Change250      *float64 `json:"change250"`
	// Trading value in billion VND; vsIndex in percentage points against VN-Index over the same dates.
	DrawdownMaxPct *float64 `json:"drawdownMaxPct"`
	DrawdownNowPct *float64 `json:"drawdownNowPct"`
	AvgValue20     *float64 `json:"avgValue20"`
	Support        *float64 `json:"support"`
	Resistance     *float64 `json:"resistance"`
	VsSupport      *float64 `json:"vsSupport"`
	VsResistance   *float64 `json:"vsResistance"`
	VsIndex20      *float64 `json:"vsIndex20"`
	VsIndex60      *float64 `json:"vsIndex60"`
	VsIndex120     *float64 `json:"vsIndex120"`
	VsIndex250     *float64 `json:"vsIndex250"`
	// Signals are derived from the fields above, so saved readings get them too.
	Signals []signalDTO `json:"signals"`
}

// signalDTO is one group's reference reading; an empty bias means no data or no direction.
type signalDTO struct {
	Group string `json:"group"`
	Bias  string `json:"bias"`
	Code  string `json:"code"`
}

func toTechnicalDTO(t *domain.Technical) *technicalDTO {
	if t == nil {
		return nil
	}
	signals := make([]signalDTO, 0, 5)
	for _, s := range domain.Assess(t) {
		signals = append(signals, signalDTO{Group: s.Group, Bias: string(s.Bias), Code: s.Code})
	}
	return &technicalDTO{
		Bars: t.Bars, LastDate: t.LastDate.Format("2006-01-02"), LastClose: t.LastClose,
		SMA20: t.SMA20, SMA50: t.SMA50, SMA200: t.SMA200, VsSMA20: t.VsSMA20, VsSMA50: t.VsSMA50, VsSMA200: t.VsSMA200,
		RSI14: t.RSI14, MACD: t.MACD, MACDSignal: t.MACDSignal, MACDHistogram: t.MACDHistogram, ATR14Pct: t.ATR14Pct,
		ADX14: t.ADX14, PlusDI: t.PlusDI, MinusDI: t.MinusDI,
		BBUpper: t.BBUpper, BBLower: t.BBLower, BBWidthPct: t.BBWidthPct, BBWidthRank120: t.BBWidthRank120,
		OBV20Pct: t.OBV20Pct, RangePos60: t.RangePos60, Signals: signals,
		VolumeRatio20: t.VolumeRatio20, AvgVolume20: t.AvgVolume20,
		High20: t.High20, Low20: t.Low20, VsHigh20: t.VsHigh20, VsLow20: t.VsLow20,
		High60: t.High60, Low60: t.Low60, VsHigh60: t.VsHigh60, VsLow60: t.VsLow60,
		Change20: t.Change20, Change60: t.Change60, Change120: t.Change120, Change250: t.Change250,
		DrawdownMaxPct: t.DrawdownMaxPct, DrawdownNowPct: t.DrawdownNowPct, AvgValue20: t.AvgValue20, Support: t.Support, Resistance: t.Resistance, VsSupport: t.VsSupport, VsResistance: t.VsResistance, VsIndex20: t.VsIndex20, VsIndex60: t.VsIndex60, VsIndex120: t.VsIndex120, VsIndex250: t.VsIndex250,
	}
}

// dataDTO says whether the last bar is final (see domain.DataState); sessionDate is the latest session it is judged against.
type dataDTO struct {
	State       string `json:"state"`
	SessionDate string `json:"sessionDate"`
}

func toDataDTO(d domain.DataStatus) dataDTO {
	return dataDTO{State: string(d.State), SessionDate: d.SessionDate}
}

type snapshotDTO struct {
	Symbol    string        `json:"symbol"`
	Technical *technicalDTO `json:"technical"`
	Data      dataDTO       `json:"data"`
}

type analysisDTO struct {
	Symbol      string        `json:"symbol"`
	Style       string        `json:"style"`
	Margin      bool          `json:"margin"`
	Locale      string        `json:"locale"`
	Text        string        `json:"text"`
	Model       string        `json:"model"`
	GeneratedAt time.Time     `json:"generatedAt"`
	Technical   *technicalDTO `json:"technical"`
	Data        dataDTO       `json:"data"`
	// The headings the reading uses, in order (see insight/application/prompts.go).
	Sections []string `json:"sections"`
	// Verdict is buy, not_yet or insufficient for the admin, absent for everyone else.
	Verdict string `json:"verdict,omitempty"`
	// DroppedParts counts lines and sentences removed because their numbers did not match the facts.
	DroppedParts int `json:"droppedParts"`
}

// answerDTO is the reply to a question about one symbol.
type answerDTO struct {
	Symbol       string    `json:"symbol"`
	Question     string    `json:"question"`
	Answer       string    `json:"answer"`
	Model        string    `json:"model"`
	GeneratedAt  time.Time `json:"generatedAt"`
	Data         dataDTO   `json:"data"`
	DroppedParts int       `json:"droppedParts"`
}
