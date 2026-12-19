package config

import (
	"fmt"
	"time"
)

// Alert is the price, volume and news alerts feature.
type Alert struct {
	AlertMax int `envconfig:"ALERT_MAX" default:"50"`
	// How often active price and volume alerts are checked against cached market data.
	AlertInterval time.Duration `envconfig:"ALERT_INTERVAL" default:"15s"`
	// How often news alerts search for articles (spends TinyFish quota); 0 turns news alerts off.
	AlertNewsInterval   time.Duration `envconfig:"ALERT_NEWS_INTERVAL" default:"2h"`
	AlertNewsMaxSymbols int           `envconfig:"ALERT_NEWS_MAX_SYMBOLS" default:"20"`
}

func (a Alert) validate() error {
	switch {
	case a.AlertMax < 1 || a.AlertMax > 500:
		return fmt.Errorf("ALERT_MAX must be 1-500")
	case a.AlertInterval < 5*time.Second:
		return fmt.Errorf("ALERT_INTERVAL must be at least 5s")
	case a.AlertNewsInterval != 0 && a.AlertNewsInterval < 10*time.Minute:
		return fmt.Errorf("ALERT_NEWS_INTERVAL must be 0 (off) or at least 10m")
	case a.AlertNewsMaxSymbols < 1 || a.AlertNewsMaxSymbols > 200:
		return fmt.Errorf("ALERT_NEWS_MAX_SYMBOLS must be 1-200")
	}
	return nil
}
