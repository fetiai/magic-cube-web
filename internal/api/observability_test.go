package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"magic-cube/internal/jobs"
)

// TestHealthEndpoints checks the three probes respond.
func TestHealthEndpoints(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1})

	for _, path := range []string{"/livez", "/readyz", "/startupz"} {
		status, _ := do(t, server, http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", path, status)
		}
	}
}

// TestReadinessIgnoresQueuePressure checks a full queue does not report
// unreadiness. Overload is already answered with a 429; reporting unready
// would pull the instance out of rotation exactly when it is working.
func TestReadinessIgnoresQueuePressure(t *testing.T) {
	server := fastServer(t, jobs.Config{
		Workers: 1, QueueSize: 1, JobTimeout: 30 * time.Second,
	})

	for range 10 {
		do(t, server, http.MethodPost, "/api/v1/solve",
			`{"algorithm":"steepest_ascent"}`)
	}

	status, _ := do(t, server, http.MethodGet, "/readyz", "")
	if status != http.StatusOK {
		t.Errorf("readyz = %d under queue pressure, want 200", status)
	}
}

// TestReadinessFailsWhileDraining checks shutdown removes the instance from
// rotation before it stops serving.
func TestReadinessFailsWhileDraining(t *testing.T) {
	server := New(Config{
		CORSOrigins:   []string{"*"},
		ShutdownGrace: time.Second,
		Jobs:          jobs.Config{Workers: 1},
	})

	if status, _ := do(t, server, http.MethodGet, "/readyz", ""); status != http.StatusOK {
		t.Fatalf("readyz = %d before draining, want 200", status)
	}

	server.draining.Store(true)

	if status, _ := do(t, server, http.MethodGet, "/readyz", ""); status != http.StatusServiceUnavailable {
		t.Errorf("readyz = %d while draining, want 503", status)
	}

	// Liveness must stay up: the process is healthy, just not taking work.
	if status, _ := do(t, server, http.MethodGet, "/livez", ""); status != http.StatusOK {
		t.Errorf("livez = %d while draining, want 200", status)
	}

	server.jobs.Shutdown(time.Second)
}

// TestMetricsReflectOutcomes checks counters move as jobs finish.
func TestMetricsReflectOutcomes(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: time.Minute})

	id := submit(t, server, `{"algorithm":"genetic","parameters":{"population":4,"iteration":1}}`)
	if final := waitFor(t, server, id, time.Minute); final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q", final.Status)
	}

	status, raw := do(t, server, http.MethodGet, "/metrics", "")
	if status != http.StatusOK {
		t.Fatalf("metrics: status %d", status)
	}

	body := string(raw)
	for _, metric := range []string{
		"magiccube_jobs_submitted_total",
		"magiccube_jobs_succeeded_total",
		"magiccube_queue_depth",
		"magiccube_workers_busy",
	} {
		if !strings.Contains(body, metric) {
			t.Errorf("metrics output is missing %s", metric)
		}
	}

	if !strings.Contains(body, "magiccube_jobs_succeeded_total 1") {
		t.Errorf("succeeded counter did not move; body:\n%s", body)
	}
}

// TestUnknownRouteIsAProblem checks even a 404 uses the one error shape.
func TestUnknownRouteIsAProblem(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1})

	status, raw := do(t, server, http.MethodGet, "/api/v1/nope", "")
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", status)
	}
	if !strings.Contains(string(raw), `"code"`) {
		t.Errorf("404 is not a problem document: %s", raw)
	}
}

// TestRootRedirectsToFrontend checks the service root points a browser at
// the front end rather than answering with a 404 problem document.
func TestRootRedirectsToFrontend(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusFound {
		t.Errorf("status = %d, want 302", response.StatusCode)
	}
	if location := response.Header.Get("Location"); location != frontendURL {
		t.Errorf("Location = %q, want %q", location, frontendURL)
	}
}
