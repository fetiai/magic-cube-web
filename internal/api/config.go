package api

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults for every setting. They are chosen so the server runs usefully
// with no environment at all.
const (
	defaultPort         = 3000
	defaultMaxBodyBytes = 1 << 20 // 1 MiB
	defaultCORSOrigin   = "http://127.0.0.1:8000"
)

// LoadConfig reads configuration from the environment.
//
// Invalid values fail here rather than falling back to a default, because a
// silently ignored setting is worse than a refusal to start: the operator
// believes the server is configured one way while it runs another.
func LoadConfig() (Config, error) {
	config := Config{
		Port:         defaultPort,
		MaxBodyBytes: defaultMaxBodyBytes,
		CORSOrigins:  []string{defaultCORSOrigin, "http://localhost:8000"},
	}

	if err := intFromEnv("MAGIC_CUBE_PORT", &config.Port, 1, 65535); err != nil {
		return config, err
	}
	if err := intFromEnv("MAGIC_CUBE_MAX_BODY_BYTES", &config.MaxBodyBytes, 1024, 1<<30); err != nil {
		return config, err
	}

	if raw, ok := os.LookupEnv("MAGIC_CUBE_CORS_ORIGINS"); ok {
		origins := splitAndTrim(raw)
		if len(origins) == 0 {
			return config, fmt.Errorf("MAGIC_CUBE_CORS_ORIGINS is set but empty")
		}
		config.CORSOrigins = origins
	}

	return config, nil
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
