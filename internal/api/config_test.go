package api

import (
	"testing"
	"time"
)

// TestConfigDefaults checks the server is usable with no environment set.
func TestConfigDefaults(t *testing.T) {
	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("defaults must be valid: %v", err)
	}
	if config.Port != defaultPort {
		t.Errorf("port = %d, want %d", config.Port, defaultPort)
	}
	if config.Jobs.Workers < 1 {
		t.Errorf("workers = %d, want at least 1", config.Jobs.Workers)
	}
	if config.Jobs.JobTimeout <= 0 {
		t.Error("job timeout must be positive")
	}
}

// TestConfigRejectsInvalidValues checks a bad setting stops the server rather
// than being silently replaced by a default. An ignored setting is worse
// than a refusal to start: the operator believes one thing is configured
// while another is running.
func TestConfigRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"port not a number", "MAGIC_CUBE_PORT", "http"},
		{"port out of range", "MAGIC_CUBE_PORT", "70000"},
		{"port zero", "MAGIC_CUBE_PORT", "0"},
		{"workers zero", "MAGIC_CUBE_WORKERS", "0"},
		{"workers negative", "MAGIC_CUBE_WORKERS", "-4"},
		{"queue size zero", "MAGIC_CUBE_QUEUE_SIZE", "0"},
		{"timeout not a duration", "MAGIC_CUBE_JOB_TIMEOUT", "soon"},
		{"timeout too short", "MAGIC_CUBE_JOB_TIMEOUT", "1ms"},
		{"ttl too short", "MAGIC_CUBE_JOB_TTL", "1s"},
		{"empty cors origins", "MAGIC_CUBE_CORS_ORIGINS", " , , "},
		{"unknown log level", "MAGIC_CUBE_LOG_LEVEL", "verbose"},
		{"unknown log format", "MAGIC_CUBE_LOG_FORMAT", "xml"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := LoadConfig(); err == nil {
				t.Errorf("%s=%q was accepted; it should fail at startup", tc.key, tc.value)
			}
		})
	}
}

// TestConfigAcceptsValidValues checks settings actually take effect.
func TestConfigAcceptsValidValues(t *testing.T) {
	t.Setenv("MAGIC_CUBE_PORT", "8080")
	t.Setenv("MAGIC_CUBE_WORKERS", "3")
	t.Setenv("MAGIC_CUBE_JOB_TIMEOUT", "45s")
	t.Setenv("MAGIC_CUBE_CORS_ORIGINS", "https://a.example, https://b.example")
	t.Setenv("MAGIC_CUBE_LOG_FORMAT", "text")

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("valid settings rejected: %v", err)
	}

	if config.Port != 8080 {
		t.Errorf("port = %d, want 8080", config.Port)
	}
	if config.Jobs.Workers != 3 {
		t.Errorf("workers = %d, want 3", config.Jobs.Workers)
	}
	if config.Jobs.JobTimeout != 45*time.Second {
		t.Errorf("job timeout = %s, want 45s", config.Jobs.JobTimeout)
	}
	if len(config.CORSOrigins) != 2 {
		t.Errorf("cors origins = %v, want 2 entries", config.CORSOrigins)
	}
	if config.LogFormat != "text" {
		t.Errorf("log format = %q, want text", config.LogFormat)
	}
}
