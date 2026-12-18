// Command api runs the HTTP API server.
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
	cfg, err := config.Load()
	if err != nil {
		bootstrap.NewLogger("error").Error("config error", "err", err)
		os.Exit(1)
	}
	log := bootstrap.NewLogger(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bootstrap.RunAPI(ctx, cfg, log); err != nil {
		log.Error("api stopped with error", "err", err)
		os.Exit(1)
	}
}
