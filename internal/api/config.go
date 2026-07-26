package api

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"magic-cube/internal/jobs"
)

// Defaults for every setting. They are chosen so the server runs usefully
// with no environment at all.
const (
	defaultPort          = 3000
	defaultMaxBodyBytes  = 1 << 20 // 1 MiB
	defaultRateLimit     = 60      // requests per minute per IP
	defaultShutdownGrace = 30 * time.Second
)

// LoadConfig reads configuration from the environment.
//
// Invalid values fail here rather than falling back to a default, because a
// silently ignored setting is worse than a refusal to start: the operator
// believes the server is configured one way while it runs another.
func LoadConfig() (Config, error) {
	config := Config{
		Port:          defaultPort,
		MaxBodyBytes:  defaultMaxBodyBytes,
		RateLimit:     defaultRateLimit,
		ShutdownGrace: defaultShutdownGrace,
		// The deployed front end plus the local static server it grew out of.
		// An origin is scheme + host only, so the GitHub Pages entry covers
		// every path under it.
		CORSOrigins: []string{"https://fetiai.github.io", "http://127.0.0.1:8000", "http://localhost:8000"},
		Jobs: jobs.Config{
			// The searches are CPU-bound with no I/O to overlap, so this is
			// sized from cores. One is left free so the HTTP layer stays
			// responsive: polling must not be starved by the work it polls.
			Workers:    max(1, runtime.NumCPU()-1),
			QueueSize:  64,
			JobTimeout: 10 * time.Minute,
			Retention:  time.Hour,
			MaxJobs:    1000,
		},
	}

	for _, setting := range []struct {
		name   string
		target *int
		min    int
		max    int
	}{
		{"MAGIC_CUBE_PORT", &config.Port, 1, 65535},
		{"MAGIC_CUBE_MAX_BODY_BYTES", &config.MaxBodyBytes, 1024, 1 << 30},
		{"MAGIC_CUBE_RATE_LIMIT", &config.RateLimit, 0, 1_000_000},
		{"MAGIC_CUBE_WORKERS", &config.Jobs.Workers, 1, 1024},
		{"MAGIC_CUBE_QUEUE_SIZE", &config.Jobs.QueueSize, 1, 100_000},
		{"MAGIC_CUBE_MAX_JOBS", &config.Jobs.MaxJobs, 1, 1_000_000},
	} {
		if err := intFromEnv(setting.name, setting.target, setting.min, setting.max); err != nil {
			return config, err
		}
	}

	for _, setting := range []struct {
		name   string
		target *time.Duration
		min    time.Duration
		max    time.Duration
	}{
		{"MAGIC_CUBE_JOB_TIMEOUT", &config.Jobs.JobTimeout, time.Second, 24 * time.Hour},
		{"MAGIC_CUBE_JOB_TTL", &config.Jobs.Retention, time.Minute, 30 * 24 * time.Hour},
		{"MAGIC_CUBE_SHUTDOWN_GRACE", &config.ShutdownGrace, time.Second, 10 * time.Minute},
	} {
		if err := durationFromEnv(setting.name, setting.target, setting.min, setting.max); err != nil {
			return config, err
		}
	}

	if raw, ok := os.LookupEnv("MAGIC_CUBE_CORS_ORIGINS"); ok {
		origins := splitAndTrim(raw)
		if len(origins) == 0 {
			return config, fmt.Errorf("MAGIC_CUBE_CORS_ORIGINS is set but empty")
		}
		config.CORSOrigins = origins
	}

	level, err := logLevelFromEnv()
	if err != nil {
		return config, err
	}
	config.LogLevel = level

	format := strings.ToLower(strings.TrimSpace(os.Getenv("MAGIC_CUBE_LOG_FORMAT")))
	switch format {
	case "", "json":
		config.LogFormat = "json"
	case "text":
		config.LogFormat = "text"
	default:
		return config, fmt.Errorf("MAGIC_CUBE_LOG_FORMAT: %q is not json or text", format)
	}

	return config, nil
}

func logLevelFromEnv() (slog.Level, error) {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("MAGIC_CUBE_LOG_LEVEL")))
	switch raw {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo,
			fmt.Errorf("MAGIC_CUBE_LOG_LEVEL: %q is not debug, info, warn or error", raw)
	}
}

func intFromEnv(name string, target *int, min, max int) error {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("%s: %q is not an integer", name, raw)
	}
	if value < min || value > max {
		return fmt.Errorf("%s: %d is outside the allowed range %d..%d", name, value, min, max)
	}
	*target = value
	return nil
}

func durationFromEnv(name string, target *time.Duration, min, max time.Duration) error {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return nil
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("%s: %q is not a duration (try 30s, 5m, 1h)", name, raw)
	}
	if value < min || value > max {
		return fmt.Errorf("%s: %s is outside the allowed range %s..%s", name, value, min, max)
	}
	*target = value
	return nil
}

func splitAndTrim(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// NewLogger builds the logger described by the config.
func NewLogger(config Config) *slog.Logger {
	options := &slog.HandlerOptions{Level: config.LogLevel}
	if config.LogFormat == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, options))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, options))
}
