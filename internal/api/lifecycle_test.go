package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"magic-cube/internal/jobs"
	"magic-cube/internal/solver"
)

// fastServer uses a short job timeout so timeout behaviour is testable
// without waiting minutes.
func fastServer(t *testing.T, config jobs.Config) *Server {
	t.Helper()
	server := New(Config{CORSOrigins: []string{"*"}, Jobs: config})
	t.Cleanup(func() { server.jobs.Shutdown(2 * time.Second) })
	return server
}

func do(t *testing.T, server *Server, method, path, body string) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()

	raw, _ := io.ReadAll(response.Body)
	return response.StatusCode, raw
}

// submit posts a solve request and returns the new job id.
func submit(t *testing.T, server *Server, body string) string {
	t.Helper()

	status, raw := do(t, server, http.MethodPost, "/api/v1/solve", body)
	if status != http.StatusAccepted {
		t.Fatalf("submit: status %d, body %s", status, raw)
	}

	var response submitResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatalf("submit: decode: %v", err)
	}
	if response.JobID == "" {
		t.Fatal("submit: no job id returned")
	}
	// The job may already have been picked up by a worker by the time the
	// response is written, so running is as valid as queued here. Asserting
	// queued alone makes the test depend on losing a race with the pool.
	if response.Status != jobs.StatusQueued && response.Status != jobs.StatusRunning {
		t.Errorf("submit: status = %q, want queued or running", response.Status)
	}
	return response.JobID
}

// waitFor polls until the job reaches a terminal state.
func waitFor(t *testing.T, server *Server, id string, timeout time.Duration) statusResponse {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		status, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id, "")
		if status != http.StatusOK {
			t.Fatalf("poll: status %d, body %s", status, raw)
		}

		var response statusResponse
		if err := json.Unmarshal(raw, &response); err != nil {
			t.Fatalf("poll: decode: %v", err)
		}
		if response.Status.Terminal() {
			return response
		}
		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("job %s did not finish within %s", id, timeout)
	return statusResponse{}
}

// TestJobLifecycle walks a run from submission to result.
func TestJobLifecycle(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: 60 * time.Second})

	id := submit(t, server, `{"algorithm":"stochastic","seed":7,"parameters":{"max_iteration":200}}`)

	final := waitFor(t, server, id, 60*time.Second)
	if final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q, error = %+v", final.Status, final.Error)
	}
	if final.StartedAt == nil || final.FinishedAt == nil {
		t.Error("succeeded job is missing start or finish timestamps")
	}

	status, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result?max_points=0", "")
	if status != http.StatusOK {
		t.Fatalf("result: status %d, body %s", status, raw)
	}

	var result resultResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("result: decode: %v", err)
	}

	if len(result.InitialState) != solver.CellCount {
		t.Errorf("initial_state has %d values, want %d", len(result.InitialState), solver.CellCount)
	}
	if len(result.FinalState) != solver.CellCount {
		t.Errorf("final_state has %d values, want %d", len(result.FinalState), solver.CellCount)
	}
	if !solver.IsPermutation(result.FinalState) {
		t.Error("final_state is not a permutation of 1..125")
	}
	if len(result.ObjectiveLogs) != len(result.SwapLogs)+1 {
		t.Errorf("objective logs = %d, swap logs = %d; want logs == swaps+1",
			len(result.ObjectiveLogs), len(result.SwapLogs))
	}
	if result.Summary.FinalObjectiveValue != result.ObjectiveLogs[len(result.ObjectiveLogs)-1] {
		t.Error("summary final value disagrees with the last objective log entry")
	}
}

// TestResultNotReady checks the result endpoint refuses before completion
// rather than returning a partial payload.
func TestResultNotReady(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 60 * time.Second})

	// Steepest ascent is slow enough that the result is not ready at once.
	id := submit(t, server, `{"algorithm":"steepest_ascent"}`)

	status, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result", "")
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body %s", status, raw)
	}

	var problem Problem
	if err := json.Unmarshal(raw, &problem); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if problem.Code != CodeResultNotReady {
		t.Errorf("code = %q, want %q", problem.Code, CodeResultNotReady)
	}

	do(t, server, http.MethodDelete, "/api/v1/jobs/"+id, "")
}

// TestCancelStopsRun checks cancellation actually interrupts a long search.
// Without the cooperative checks inside the algorithm loops there would be
// no way to stop a CPU-bound run.
func TestCancelStopsRun(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 5 * time.Minute})

	// Steepest ascent has no iteration cap and takes seconds per run.
	id := submit(t, server, `{"algorithm":"steepest_ascent"}`)

	// Let it start.
	time.Sleep(300 * time.Millisecond)

	status, raw := do(t, server, http.MethodDelete, "/api/v1/jobs/"+id, "")
	if status != http.StatusAccepted {
		t.Fatalf("cancel: status %d, body %s", status, raw)
	}

	final := waitFor(t, server, id, 30*time.Second)
	if final.Status != jobs.StatusCancelled {
		t.Errorf("status = %q, want cancelled", final.Status)
	}

	// A cancelled job has no result.
	resultStatus, _ := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result", "")
	if resultStatus != http.StatusConflict {
		t.Errorf("result status = %d, want 409", resultStatus)
	}
}

// TestCancelUnknownAndFinished covers the error paths of cancellation.
func TestCancelUnknownAndFinished(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: 60 * time.Second})

	status, _ := do(t, server, http.MethodDelete, "/api/v1/jobs/does-not-exist", "")
	if status != http.StatusNotFound {
		t.Errorf("unknown job: status = %d, want 404", status)
	}

	id := submit(t, server, `{"algorithm":"genetic","parameters":{"population":4,"iteration":2}}`)
	waitFor(t, server, id, 60*time.Second)

	status, raw := do(t, server, http.MethodDelete, "/api/v1/jobs/"+id, "")
	if status != http.StatusConflict {
		t.Fatalf("finished job: status = %d, want 409; body %s", status, raw)
	}

	var problem Problem
	json.Unmarshal(raw, &problem)
	if problem.Code != CodeJobNotCancellable {
		t.Errorf("code = %q, want %q", problem.Code, CodeJobNotCancellable)
	}
}

// TestJobTimeout checks the wall-clock backstop. Steepest ascent and
// sideways move have no iteration cap of their own, so this is the only
// thing that bounds them.
func TestJobTimeout(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 500 * time.Millisecond})

	id := submit(t, server, `{"algorithm":"steepest_ascent"}`)

	final := waitFor(t, server, id, 60*time.Second)
	if final.Status != jobs.StatusFailed {
		t.Fatalf("status = %q, want failed", final.Status)
	}
	if final.Error == nil || final.Error.Code != jobs.FailureTimeout {
		t.Errorf("error = %+v, want code %q", final.Error, jobs.FailureTimeout)
	}
}

// TestQueueFull checks overload is reported immediately rather than absorbed
// into unbounded latency.
func TestQueueFull(t *testing.T) {
	server := fastServer(t, jobs.Config{
		Workers: 1, QueueSize: 1, JobTimeout: 30 * time.Second,
	})

	body := `{"algorithm":"steepest_ascent"}`
	sawQueueFull := false

	for range 20 {
		status, raw := do(t, server, http.MethodPost, "/api/v1/solve", body)
		if status == http.StatusTooManyRequests {
			var problem Problem
			json.Unmarshal(raw, &problem)
			if problem.Code != CodeQueueFull {
				t.Errorf("code = %q, want %q", problem.Code, CodeQueueFull)
			}
			sawQueueFull = true
			break
		}
	}

	if !sawQueueFull {
		t.Error("queue never reported full despite a queue size of 1")
	}
}

// TestUnknownJob checks both read paths reject an unknown id.
func TestUnknownJob(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1})

	for _, path := range []string{
		"/api/v1/jobs/nope",
		"/api/v1/jobs/nope/result",
	} {
		status, raw := do(t, server, http.MethodGet, path, "")
		if status != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", path, status)
		}

		var problem Problem
		json.Unmarshal(raw, &problem)
		if problem.Code != CodeJobNotFound {
			t.Errorf("%s: code = %q, want %q", path, problem.Code, CodeJobNotFound)
		}
	}
}

// TestJobList checks submitted jobs are listed.
func TestJobList(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: 60 * time.Second})

	first := submit(t, server, `{"algorithm":"genetic","parameters":{"population":4,"iteration":1}}`)
	second := submit(t, server, `{"algorithm":"genetic","parameters":{"population":4,"iteration":1}}`)

	status, raw := do(t, server, http.MethodGet, "/api/v1/jobs", "")
	if status != http.StatusOK {
		t.Fatalf("list: status %d", status)
	}

	var listing struct {
		Jobs  []statusResponse `json:"jobs"`
		Count int              `json:"count"`
	}
	if err := json.Unmarshal(raw, &listing); err != nil {
		t.Fatalf("decode: %v", err)
	}

	found := map[string]bool{}
	for _, job := range listing.Jobs {
		found[job.JobID] = true
	}
	if !found[first] || !found[second] {
		t.Error("listing does not contain both submitted jobs")
	}
}

// TestGeneticHasNoSwapLogs checks the genetic algorithm reports a null
// trajectory. An empty array would claim it solved without moving.
func TestGeneticHasNoSwapLogs(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 60 * time.Second})

	id := submit(t, server, `{"algorithm":"genetic","seed":3,"parameters":{"population":6,"iteration":3}}`)
	if final := waitFor(t, server, id, 60*time.Second); final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q, error %+v", final.Status, final.Error)
	}

	_, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result?max_points=0", "")

	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["swap_logs"] != nil {
		t.Errorf("swap_logs = %v, want null for a population method", body["swap_logs"])
	}
}

// TestSameSeedSameResultOverHTTP checks reproducibility survives the whole
// stack, not just the solver package.
func TestSameSeedSameResultOverHTTP(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: 60 * time.Second})

	body := `{"algorithm":"genetic","seed":99,"parameters":{"population":8,"iteration":4}}`

	fetch := func() resultResponse {
		id := submit(t, server, body)
		if final := waitFor(t, server, id, 60*time.Second); final.Status != jobs.StatusSucceeded {
			t.Fatalf("status = %q", final.Status)
		}
		_, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result?max_points=0", "")

		var result resultResponse
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return result
	}

	first, second := fetch(), fetch()

	if first.Summary.FinalObjectiveValue != second.Summary.FinalObjectiveValue {
		t.Errorf("same seed gave different final values: %d vs %d",
			first.Summary.FinalObjectiveValue, second.Summary.FinalObjectiveValue)
	}
	for i := range first.FinalState {
		if first.FinalState[i] != second.FinalState[i] {
			t.Fatalf("same seed gave different final states at index %d", i)
		}
	}
}
