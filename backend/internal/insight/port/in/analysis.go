// Package in declares the insight use cases adapters may call.
package in

import (
	"context"
	"time"

	"stock-analysis/backend/internal/insight/domain"
)

// Snapshot is what the reading would be built from, without asking the model: free to show.
type Snapshot struct {
	Symbol    string
	Technical *domain.Technical
	Data      domain.DataStatus
	// Criteria grades every style, so a client can switch style without another call.
	Criteria map[domain.Style][]domain.Criterion
}

// Analysis is an AI reading of a symbol for one investment style. It assesses the data against the
// style's criteria; it never says to buy or sell.
type Analysis struct {
	// SavedID is the kept copy of this reading (empty when it could not be saved); HasChart says whether it
	// already has its chart picture.
	SavedID  string
	HasChart bool
	// Sections are the headings the model was told to write, in order, so a client can split Text.
	Sections    []string
	Symbol      string
	Style       domain.Style
	Margin      bool
	Locale      string
	Text        string
	Model       string
	GeneratedAt time.Time
	// The data the text was written from, so the screen shows the same numbers the model saw.
	Technical *domain.Technical
	// Data says whether the last bar was final when the reading was served.
	Data domain.DataStatus
	// Criteria are the grades of the style, from Technical (the numbers the text was written from).
	Criteria []domain.Criterion
	// Verdict is set only for admin readings (domain.Request.Verdict).
	Verdict domain.Verdict
	// Dropped counts the lines and sentences removed because their numbers did not match the facts.
	Dropped int
}

// Answer is the reply to one question about a symbol. It is not stored.
type Answer struct {
	Symbol      string
	Question    string
	Text        string
	Model       string
	GeneratedAt time.Time
	Data        domain.DataStatus
	Dropped     int
}

// Analyst is the insight use case.
type Analyst interface {
	Snapshot(ctx context.Context, symbol string) (Snapshot, error)
	Analyze(ctx context.Context, req domain.Request) (Analysis, error)
	// Ask answers one question about a symbol from its facts. Question and answer are never stored or logged.
	Ask(ctx context.Context, q domain.Question) (Answer, error)
	Library
}

// Library keeps a user's saved readings. Every call is scoped to userID: someone else's reading is
// domain.ErrNotFound.
type Library interface {
	// Saved lists the user's readings, newest first. symbol filters when not empty.
	Saved(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error)
	SavedOne(ctx context.Context, userID, id string) (domain.SavedReading, error)
	DeleteSaved(ctx context.Context, userID, id string) error
	// AttachChart keeps a PNG of the chart for a reading that has none yet; a reading that has one is left
	// as it is. It validates the bytes (domain.ErrChartType, ErrChartTooLarge, ErrChartSize).
	AttachChart(ctx context.Context, userID, id string, png []byte) (domain.SavedReading, error)
	// SavedChart returns the picture and its content type; a reading without one is domain.ErrNotFound.
	SavedChart(ctx context.Context, userID, id string) ([]byte, string, error)
}
