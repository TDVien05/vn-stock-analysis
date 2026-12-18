// Command worker keeps market data from DNSE LightSpeed fresh in Redis. Run exactly one instance.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"stock-analysis/backend/internal/bootstrap"
	"stock-analysis/backend/internal/platform/config"
)

func main() {
	cfg, err := config.LoadWorker()
	if err != nil {
		bootstrap.NewLogger("error").Error("config error", "err", err)
		os.Exit(1)
	}
	log := bootstrap.NewLogger(cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bootstrap.RunWorker(ctx, cfg, log); err != nil {
		log.Error("worker stopped with error", "err", err)
		os.Exit(1)
	}
}
