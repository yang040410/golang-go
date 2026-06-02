package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dashchunggk/golang-go/internal/logmonitor"
)

func main() {
	logger := log.New(os.Stderr, "nginx-log-monitor: ", log.LstdFlags)

	config, err := logmonitor.LoadConfig(".env")
	if err != nil {
		logger.Fatalf("configuration error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dispatcher := logmonitor.NewDiscordDispatcher(
		config.DiscordWebhookURL,
		&http.Client{Timeout: 10 * time.Second},
		logger,
	)
	limiter := logmonitor.NewPathRateLimiter(config.AlertLimit, config.AlertWindow, config.AlertCooldown)
	monitor := logmonitor.NewMonitor(config, dispatcher, limiter, logger)

	if err := monitor.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		logger.Fatalf("monitor stopped: %v", err)
	}
}
