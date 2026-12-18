package domain

import (
	"errors"
	"time"
)

// SavedReading is a reading a user kept to open later. It is private to that user and holds the text
// with the numbers it was written from, as they were when the model answered.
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
	GeneratedAt   time.Time
	SavedAt       time.Time
	Technical     *Technical
}

var (
	// ErrNotFound covers a saved reading that does not exist or belongs to someone else.
	ErrNotFound = errors.New("saved reading not found")
	// ErrReadingExpired means the reading to save is no longer held (or was made by someone else).
	ErrReadingExpired = errors.New("reading expired")
	// ErrSaveLimit means the user already keeps the maximum number of readings.
	ErrSaveLimit = errors.New("saved readings limit reached")
)
