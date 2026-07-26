// Command server exposes the magic cube local-search solver over HTTP.
//
// This replaces the original scratch harness, which ran all six algorithms
// against one hardcoded cube and printed the results to stdout.
package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"magic-cube/internal/api"
)

func main() {
	config, err := api.LoadConfig()
	if err != nil {
		// Configuration is validated before the logger is built, so this one
		// message goes straight to stderr.
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	logger := api.NewLogger(config)
	slog.SetDefault(logger)
	config.Logger = logger

	server := api.New(config)

	logger.Info("starting",
		"port", config.Port,
		"workers", config.Jobs.Workers,
		"queue_size", config.Jobs.QueueSize,
		"job_timeout", config.Jobs.JobTimeout,
		"cors_origins", config.CORSOrigins)

	// Serve in the background so the main goroutine can wait for a signal.
	serverErrors := make(chan error, 1)
	go func() {
		if err := server.Listen(config.Port); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		logger.Error("server failed", "error", err)
		os.Exit(1)

	case received := <-signals:
		logger.Info("shutting down", "signal", received.String())

		// Draining stops new submissions, reports unready so a load balancer
		// stops sending traffic, and gives running searches a chance to
		// finish before their contexts are cancelled.
		if err := server.Shutdown(); err != nil {
			logger.Error("shutdown failed", "error", err)
			os.Exit(1)
		}
		logger.Info("stopped")
	}
}
