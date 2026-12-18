package config

import (
	"fmt"
	"time"
)

// Paper is virtual trading: play money only, no real order is ever sent.
type Paper struct {
	PaperInitialCash int64         `envconfig:"PAPER_INITIAL_CASH" default:"100000000"`
	PaperMaxOrders   int           `envconfig:"PAPER_MAX_ORDERS" default:"5000"`
	PaperMaxPriceAge time.Duration `envconfig:"PAPER_MAX_PRICE_AGE" default:"15m"`
}

func (p Paper) validate() error {
	switch {
	case p.PaperInitialCash < 1_000_000 || p.PaperInitialCash > 1_000_000_000_000:
		return fmt.Errorf("PAPER_INITIAL_CASH must be 1e6-1e12 VND")
	case p.PaperMaxOrders < 1:
		return fmt.Errorf("PAPER_MAX_ORDERS must be at least 1")
	case p.PaperMaxPriceAge < time.Minute:
		return fmt.Errorf("PAPER_MAX_PRICE_AGE must be at least 1m")
	}
	return nil
}
