// Command server exposes the magic cube local-search solver over HTTP.
//
// This replaces the original scratch harness, which ran all six algorithms
// against one hardcoded cube and printed the results to stdout.
package main

import (
	"log/slog"
	"os"

	"magic-cube/internal/api"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	config, err := api.LoadConfig()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	config.Logger = logger

	server := api.New(config)

	logger.Info("starting server", "port", config.Port, "cors_origins", config.CORSOrigins)

	if err := server.Listen(config.Port); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
