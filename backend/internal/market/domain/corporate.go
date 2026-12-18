package domain

import "time"

// CorporateAction is one upcoming rights event of a listed company (dividend, shareholder meeting...).
// Dates are "YYYY-MM-DD" in Vietnam time like the calendar; RecordDate and ProcessDate may be empty.
type CorporateAction struct {
	Symbol      string `json:"symbol"`
	Name        string `json:"name"`
	ExDate      string `json:"exDate"`
	RecordDate  string `json:"recordDate"`
	ProcessDate string `json:"processDate"`
	Description string `json:"description"`
}

// CorporateSnapshot is what the worker stores: every upcoming event and when it was fetched.
type CorporateSnapshot struct {
	Actions   []CorporateAction `json:"actions"`
	FetchedAt time.Time         `json:"fetchedAt"`
}
