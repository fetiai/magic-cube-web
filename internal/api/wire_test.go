package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"magic-cube/internal/jobs"
	"magic-cube/internal/solver"
)

// TestSwapLogWireShape pins the exact JSON a swap becomes.
//
// Consumers index a swap positionally, taking element 0 as the source
// coordinate and element 1 as the target. Serialising the underlying struct
// by field name would produce objects instead and break every replay, so
// this is checked against a literal rather than by round-tripping through
// Go, which would pass for either shape.
func TestSwapLogWireShape(t *testing.T) {
	swaps := []solver.Swap{
		{{0, 1, 2}, {3, 1, 1}},
		{{1, 0, 2}, {1, 3, 2}},
	}

	encoded, err := json.Marshal(swaps)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	const want = `[[[0,1,2],[3,1,1]],[[1,0,2],[1,3,2]]]`
	if string(encoded) != want {
		t.Errorf("swap logs marshal to\n  %s\nwant\n  %s", encoded, want)
	}
}

// TestSwapLogNullVersusEmpty pins the difference between a population method
// reporting no trajectory and a search that solved without moving.
func TestSwapLogNullVersusEmpty(t *testing.T) {
	none, err := json.Marshal(struct {
		SwapLogs []solver.Swap `json:"swap_logs"`
	}{SwapLogs: nil})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(none) != `{"swap_logs":null}` {
		t.Errorf("nil swap logs marshal to %s, want {\"swap_logs\":null}", none)
	}

	empty, err := json.Marshal(struct {
		SwapLogs []solver.Swap `json:"swap_logs"`
	}{SwapLogs: []solver.Swap{}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(empty) != `{"swap_logs":[]}` {
		t.Errorf("empty swap logs marshal to %s, want {\"swap_logs\":[]}", empty)
	}
}

// TestGoldenRunOverHTTP is the end-to-end check that the recorded search
// survives the whole stack unchanged: solver, job layer, DTO and JSON.
//
// Steepest ascent only enumerates neighbours in order, so this run is
// deterministic and must always produce these numbers.
func TestGoldenRunOverHTTP(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 2 * time.Minute})

	stateBody, err := json.Marshal(goldenInitialState)
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}

	id := submit(t, server, `{"algorithm":"steepest_ascent","objective_function":`+
		`"violated_magic_sum_count","initial_state":`+string(stateBody)+`}`)

	if final := waitFor(t, server, id, 3*time.Minute); final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q, error %+v", final.Status, final.Error)
	}

	status, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result?max_points=0", "")
	if status != http.StatusOK {
		t.Fatalf("result: status %d", status)
	}

	var result resultResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if got, want := len(result.SwapLogs), 38; got != want {
		t.Errorf("swap_logs length = %d, want %d", got, want)
	}
	if got, want := len(result.ObjectiveLogs), 39; got != want {
		t.Errorf("objective_function_logs length = %d, want %d", got, want)
	}
	if got, want := result.Summary.InitialObjectiveValue, 109; got != want {
		t.Errorf("initial objective value = %d, want %d", got, want)
	}
	if got, want := result.Summary.FinalObjectiveValue, 65; got != want {
		t.Errorf("final objective value = %d, want %d", got, want)
	}
	if result.Summary.Solved {
		t.Error("summary reports solved, but the final objective value is not zero")
	}

	// The state echoed back must be the one submitted, so a client can
	// reproduce the run from the response alone.
	for i := range goldenInitialState {
		if result.InitialState[i] != goldenInitialState[i] {
			t.Fatalf("initial_state differs from the submitted cube at index %d", i)
		}
	}

	// Replaying the swaps over the initial state must reach the final state.
	// This is the property the animation depends on.
	replayed := append([]int(nil), result.InitialState...)
	for _, swap := range result.SwapLogs {
		a := swap[0][0]*25 + swap[0][1]*5 + swap[0][2]
		b := swap[1][0]*25 + swap[1][1]*5 + swap[1][2]
		replayed[a], replayed[b] = replayed[b], replayed[a]
	}
	for i := range replayed {
		if replayed[i] != result.FinalState[i] {
			t.Fatalf("replaying swap_logs diverges from final_state at index %d", i)
		}
	}
}

// TestRestartResultCarriesBoundaries checks random restart publishes the
// data a consumer needs to replay a search containing discontinuities.
func TestRestartResultCarriesBoundaries(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 3 * time.Minute})

	id := submit(t, server,
		`{"algorithm":"random_restart","seed":5,"parameters":{"max_restart":2}}`)

	if final := waitFor(t, server, id, 4*time.Minute); final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q, error %+v", final.Status, final.Error)
	}

	_, raw := do(t, server, http.MethodGet, "/api/v1/jobs/"+id+"/result?max_points=0", "")

	var result resultResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	boundaries := result.Details.RestartBoundaries
	states := result.Details.RestartStates

	if len(boundaries) != len(states) {
		t.Fatalf("%d restart boundaries but %d recorded states",
			len(boundaries), len(states))
	}

	// A restart contributes an objective value without a swap, so the plain
	// swaps+1 relation does not hold here; the restarts make up the rest.
	want := len(result.SwapLogs) + len(boundaries) + 1
	if len(result.ObjectiveLogs) != want {
		t.Errorf("objective logs = %d, want %d (%d swaps + %d restarts + 1)",
			len(result.ObjectiveLogs), want, len(result.SwapLogs), len(boundaries))
	}

	for i, state := range states {
		if !solver.IsPermutation(state) {
			t.Errorf("restart_states[%d] is not a permutation of 1..125", i)
		}
	}
}

// TestDownsamplingIsReported checks a thinned response says so, and that
// asking for the full series returns it. A client replaying a search must
// not silently receive a shortened objective log.
func TestDownsamplingIsReported(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 1, JobTimeout: 2 * time.Minute})

	// A slow cooling rate produces far more samples than the default bound.
	id := submit(t, server,
		`{"algorithm":"simulated_annealing","seed":11,`+
			`"parameters":{"initial_temperature":1000,"cooling_rate":0.9995}}`)

	if final := waitFor(t, server, id, 3*time.Minute); final.Status != jobs.StatusSucceeded {
		t.Fatalf("status = %q, error %+v", final.Status, final.Error)
	}

	_, rawFull := do(t, server, http.MethodGet,
		"/api/v1/jobs/"+id+"/result?max_points=0", "")
	var full resultResponse
	if err := json.Unmarshal(rawFull, &full); err != nil {
		t.Fatalf("decode full: %v", err)
	}
	if full.Downsampled {
		t.Error("max_points=0 must return the full series")
	}
	if len(full.ObjectiveLogs) != len(full.SwapLogs)+1 {
		t.Errorf("full response breaks the log/swap relation: %d vs %d",
			len(full.ObjectiveLogs), len(full.SwapLogs))
	}

	_, rawThin := do(t, server, http.MethodGet,
		"/api/v1/jobs/"+id+"/result?max_points=50", "")
	var thin resultResponse
	if err := json.Unmarshal(rawThin, &thin); err != nil {
		t.Fatalf("decode thinned: %v", err)
	}

	if len(thin.Details.ProbabilityPlot) > len(full.Details.ProbabilityPlot) {
		t.Error("thinned response has more samples than the full one")
	}

	if len(full.Details.ProbabilityPlot) > 50 {
		if !thin.Downsampled {
			t.Error("response was thinned but does not report downsampled")
		}
		if len(thin.Details.ProbabilityPlot) > 50 {
			t.Errorf("probability plot has %d points, want at most 50",
				len(thin.Details.ProbabilityPlot))
		}
		// Swap logs are the move list and must never be thinned.
		if len(thin.SwapLogs) != len(full.SwapLogs) {
			t.Errorf("swap logs were thinned: %d vs %d",
				len(thin.SwapLogs), len(full.SwapLogs))
		}
	}
}

// TestDetailsAreAlgorithmSpecific checks each algorithm reports its own
// fields and not another's.
func TestDetailsAreAlgorithmSpecific(t *testing.T) {
	server := fastServer(t, jobs.Config{Workers: 2, JobTimeout: 2 * time.Minute})

	tests := []struct {
		name    string
		body    string
		present []string
		absent  []string
	}{
		{
			name:    "stochastic",
			body:    `{"algorithm":"stochastic","seed":1,"parameters":{"max_iteration":50}}`,
			present: []string{"max_iteration"},
			absent:  []string{"cooling_rate", "population", "max_restart", "max_sideways"},
		},
		{
			name: "simulated_annealing",
			body: `{"algorithm":"simulated_annealing","seed":1,` +
				`"parameters":{"initial_temperature":50,"cooling_rate":0.9}}`,
			present: []string{"stuck_iteration", "not_changed", "probability_plot"},
			absent:  []string{"max_restart", "population"},
		},
		{
			name:    "genetic",
			body:    `{"algorithm":"genetic","seed":1,"parameters":{"population":4,"iteration":2}}`,
			present: []string{"population", "final_best_value", "avg_objective_value"},
			absent:  []string{"max_sideways", "probability_plot", "max_restart"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id := submit(t, server, tc.body)
			if final := waitFor(t, server, id, 2*time.Minute); final.Status != jobs.StatusSucceeded {
				t.Fatalf("status = %q, error %+v", final.Status, final.Error)
			}

			_, raw := do(t, server, http.MethodGet,
				"/api/v1/jobs/"+id+"/result?max_points=0", "")

			var body struct {
				Details map[string]any `json:"details"`
			}
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			for _, key := range tc.present {
				if _, ok := body.Details[key]; !ok {
					t.Errorf("details is missing %q", key)
				}
			}
			for _, key := range tc.absent {
				if _, ok := body.Details[key]; ok {
					t.Errorf("details carries %q, which belongs to another algorithm", key)
				}
			}
		})
	}
}
