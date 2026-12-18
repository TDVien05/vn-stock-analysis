package config

import (
	"fmt"
	"time"
)

// Journal limits. Images go to their own bucket, private: only served to their owner.
type Journal struct {
	JournalBucket     string        `envconfig:"JOURNAL_BUCKET" default:"journal-images"`
	JournalMaxImageMB int           `envconfig:"JOURNAL_MAX_IMAGE_MB" default:"5"`
	JournalMaxImages  int           `envconfig:"JOURNAL_MAX_IMAGES_PER_TRADE" default:"5"`
	JournalMaxTrades  int           `envconfig:"JOURNAL_MAX_TRADES" default:"5000"`
	JournalReviewMax  int           `envconfig:"JOURNAL_REVIEW_RATE_LIMIT" default:"3"`
	JournalRateWin    time.Duration `envconfig:"JOURNAL_RATE_WINDOW" default:"1m"`
}

func (j Journal) validate() error {
	switch {
	case j.JournalBucket == "":
		return fmt.Errorf("JOURNAL_BUCKET must not be empty")
	case j.JournalMaxImageMB < 1 || j.JournalMaxImageMB > 20:
		return fmt.Errorf("JOURNAL_MAX_IMAGE_MB must be 1-20")
	case j.JournalMaxImages < 1 || j.JournalMaxImages > 20:
		return fmt.Errorf("JOURNAL_MAX_IMAGES_PER_TRADE must be 1-20")
	case j.JournalMaxTrades < 1:
		return fmt.Errorf("JOURNAL_MAX_TRADES must be at least 1")
	case j.JournalReviewMax < 1:
		return fmt.Errorf("JOURNAL_REVIEW_RATE_LIMIT must be at least 1")
	}
	return nil
}
