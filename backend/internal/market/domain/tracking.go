package domain

import (
	"time"
)

// TrackRequest says a user looked at a symbol that may not be tracked yet.
type TrackRequest struct {
	Symbol   string
	LastSeen time.Time
}
