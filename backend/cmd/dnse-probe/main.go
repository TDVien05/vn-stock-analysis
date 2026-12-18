// Command dnse-probe makes one signed OHLC call using DNSE_* env vars, to check credentials and what
// the configured host serves. It prints the status and body, never credentials.
//
//	set -a && . ./.env && set +a && go run ./cmd/dnse-probe HPG 1D
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"stock-analysis/backend/internal/market/adapter/out/dnse"
)

func main() {
	symbol, res := "HPG", "1D"
	if len(os.Args) > 1 {
		symbol = os.Args[1]
	}
	if len(os.Args) > 2 {
		res = os.Args[2]
	}
	cfg, err := dnse.LoadConfig()
	if err != nil {
		fail(err)
	}
	c, err := dnse.NewClient(cfg, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))
	if err != nil {
		fail(err)
	}
	fmt.Fprintf(os.Stderr, "env=%s host=%s\n", cfg.Env, cfg.BaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	now := time.Now()
	body, err := c.GetOHLC(ctx, dnse.OHLCQuery{Type: "STOCK", Symbol: symbol, Resolution: res, From: now.AddDate(0, 0, -10), To: now})
	var ae *dnse.APIError
	if errors.As(err, &ae) {
		fmt.Printf("HTTP %d code=%s\n%s\n", ae.Status, ae.Code, ae.Body)
		os.Exit(2)
	}
	if err != nil {
		fail(err)
	}
	fmt.Println(string(body))
}

func fail(err error) { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
