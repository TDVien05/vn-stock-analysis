package domain

import "time"

// Notification is what a fired alert leaves for its owner.
type Notification struct {
	ID         string
	UserID     string
	Kind       Kind
	Symbol     string
	Ref        string // dedupe key per alert: fire time, trade day or article URL
	Threshold  float64
	Value      float64 // price, or volume ratio; 0 for news
	Title      string
	URL        string
	Locale     string
	EmailState string // none, pending, sending, sent, failed
	EmailTries int
	CreatedAt  time.Time
	ReadAt     *time.Time
}

// Fire asks to fire an alert exactly as it was evaluated: the repository only fires it if the alert still
// has this threshold and armed_at, is active and has no notification with Ref yet.
type Fire struct {
	Alert Alert
	Ref   string
	Value float64
	Title string
	URL   string
}

// Article is an important news item found for a symbol.
type Article struct {
	Title       string
	URL         string
	PublishedAt *time.Time
}
