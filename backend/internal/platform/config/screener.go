package config

import "fmt"

// Screener is the saved stock-screener filters feature.
type Screener struct {
	ScreenerMaxFilters int `envconfig:"SCREENER_MAX_FILTERS" default:"20"`
}

func (s Screener) validate() error {
	if s.ScreenerMaxFilters < 1 || s.ScreenerMaxFilters > 200 {
		return fmt.Errorf("SCREENER_MAX_FILTERS must be 1-200")
	}
	return nil
}
