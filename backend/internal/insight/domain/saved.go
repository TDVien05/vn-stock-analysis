package domain

import (
	"errors"
	"time"
)

// SavedReading is a reading kept for its user, with the numbers it was written from and, once uploaded,
// a picture of the chart at that moment. It is private to that user.
type SavedReading struct {
	ID            string
	UserID        string
	Symbol        string
	Style         Style
	Margin        bool
	Locale        string
	Text          string
	Model         string
	PromptVersion string
	Sections      []string
	Verdict       Verdict
	Dropped       int
	Data          DataStatus
	Technical     *Technical
	GeneratedAt   time.Time
	SavedAt       time.Time
	// The chart picture: ChartKey is the object key (empty until uploaded).
	ChartKey        string
	ChartType       string
	ChartCapturedAt *time.Time
}

// Chart picture limits. Only PNG is taken: the browser draws it itself, and the standard library decodes its header.
const (
	MaxChartBytes = 1 << 20
	MaxChartSide  = 4000
)

var (
	// ErrNotFound covers a saved reading that does not exist, is malformed, or belongs to someone else.
	ErrNotFound = errors.New("saved reading not found")
	// ErrChartType means the upload is not a PNG image.
	ErrChartType = errors.New("insight: the chart picture must be a PNG image")
	// ErrChartTooLarge means the upload is over MaxChartBytes.
	ErrChartTooLarge = errors.New("insight: the chart picture is too large")
	// ErrChartSize means the picture's width or height is zero or over MaxChartSide.
	ErrChartSize = errors.New("insight: the chart picture has an unusable size")
)
