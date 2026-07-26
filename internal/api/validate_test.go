package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"magic-cube/internal/solver"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	return New(Config{CORSOrigins: []string{"*"}})
}

// post sends a solve request and returns the status and decoded body.
func post(t *testing.T, server *Server, body string) (int, *Problem) {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/v1/solve",
		strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()

	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode >= 400 {
		var problem Problem
		if err := json.Unmarshal(raw, &problem); err != nil {
			t.Fatalf("error response is not a problem document: %v (body %s)", err, raw)
		}
		return response.StatusCode, &problem
	}
	return response.StatusCode, nil
}

// validState returns a well-formed 125-value permutation.
func validState() []int {
	return solver.RandomState(1)
}

func stateJSON(numbers []int) string {
	encoded, _ := json.Marshal(numbers)
	return string(encoded)
}

// TestValidationRejects covers every validation rule. Each case must produce
// a 4xx with the expected machine-readable code, and must not panic: the
// solver itself performs no validation and would panic or hang on most of
// this input.
func TestValidationRejects(t *testing.T) {
	server := testServer(t)

	tests := []struct {
		name     string
		body     string
		wantCode string
	}{
		{
			name:     "not json",
			body:     `{not json at all`,
			wantCode: CodeMalformedJSON,
		},
		{
			name:     "algorithm missing",
			body:     `{}`,
			wantCode: CodeMissingField,
		},
		{
			name:     "algorithm unknown",
			body:     `{"algorithm":"simulated_annealing_v2"}`,
			wantCode: CodeUnknownAlgorithm,
		},
		{
			name:     "objective unknown",
			body:     `{"algorithm":"steepest_ascent","objective_function":"nope"}`,
			wantCode: CodeUnknownObjective,
		},
		{
			name:     "state too short",
			body:     `{"algorithm":"steepest_ascent","initial_state":` + stateJSON(validState()[:124]) + `}`,
			wantCode: CodeInvalidStateLength,
		},
		{
			name:     "state too long",
			body:     `{"algorithm":"steepest_ascent","initial_state":` + stateJSON(append(validState(), 1)) + `}`,
			wantCode: CodeInvalidStateLength,
		},
		{
			name:     "state has duplicates",
			body:     `{"algorithm":"steepest_ascent","initial_state":` + stateJSON(withDuplicate()) + `}`,
			wantCode: CodeInvalidPermutation,
		},
		{
			name:     "state value out of range",
			body:     `{"algorithm":"steepest_ascent","initial_state":` + stateJSON(withOutOfRange()) + `}`,
			wantCode: CodeInvalidPermutation,
		},
		{
			name:     "genetic rejects initial state",
			body:     `{"algorithm":"genetic","initial_state":` + stateJSON(validState()) + `}`,
			wantCode: CodeInvalidCombination,
		},
		{
			name:     "unknown parameter key",
			body:     `{"algorithm":"sideways_move","parameters":{"max_sideway":5}}`,
			wantCode: CodeUnknownParameter,
		},
		{
			name:     "parameter belongs to another algorithm",
			body:     `{"algorithm":"stochastic","parameters":{"cooling_rate":0.5}}`,
			wantCode: CodeInvalidCombination,
		},
		{
			name:     "negative max_sideways",
			body:     `{"algorithm":"sideways_move","parameters":{"max_sideways":-1}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "negative max_restart",
			body:     `{"algorithm":"random_restart","parameters":{"max_restart":-1}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "zero max_iteration",
			body:     `{"algorithm":"stochastic","parameters":{"max_iteration":0}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "negative max_iteration",
			body:     `{"algorithm":"stochastic","parameters":{"max_iteration":-1}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "cooling rate of exactly one never terminates",
			body:     `{"algorithm":"simulated_annealing","parameters":{"cooling_rate":1.0}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "cooling rate above one never terminates",
			body:     `{"algorithm":"simulated_annealing","parameters":{"cooling_rate":1.5}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "cooling rate of zero",
			body:     `{"algorithm":"simulated_annealing","parameters":{"cooling_rate":0}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "non-positive temperature",
			body:     `{"algorithm":"simulated_annealing","parameters":{"initial_temperature":0}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "population of zero divides by zero",
			body:     `{"algorithm":"genetic","parameters":{"population":0}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "population of one has nothing to breed",
			body:     `{"algorithm":"genetic","parameters":{"population":1}}`,
			wantCode: CodeParameterOutOfRange,
		},
		{
			name:     "zero generations",
			body:     `{"algorithm":"genetic","parameters":{"iteration":0}}`,
			wantCode: CodeParameterOutOfRange,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, problem := post(t, server, tc.body)

			if status < 400 || status >= 500 {
				t.Fatalf("status = %d, want a 4xx", status)
			}
			if problem == nil {
				t.Fatal("no problem document returned")
			}
			if problem.Code != tc.wantCode {
				t.Errorf("code = %q, want %q (detail: %s)",
					problem.Code, tc.wantCode, problem.Detail)
			}
			if problem.Status != status {
				t.Errorf("problem.status = %d but HTTP status = %d", problem.Status, status)
			}
			if problem.Title == "" {
				t.Error("problem has no title")
			}
			if problem.Type == "" {
				t.Error("problem has no type")
			}
		})
	}
}

// TestValidationAccepts covers the requests that must be allowed through,
// including every algorithm at its defaults.
func TestValidationAccepts(t *testing.T) {
	server := testServer(t)

	bodies := []string{
		`{"algorithm":"steepest_ascent"}`,
		`{"algorithm":"sideways_move"}`,
		`{"algorithm":"random_restart"}`,
		`{"algorithm":"stochastic"}`,
		`{"algorithm":"simulated_annealing"}`,
		`{"algorithm":"genetic"}`,
		`{"algorithm":"steepest_ascent","objective_function":"sum_of_magic_sum_differences"}`,
		`{"algorithm":"steepest_ascent","seed":42}`,
		`{"algorithm":"steepest_ascent","initial_state":` + stateJSON(validState()) + `}`,
		`{"algorithm":"sideways_move","parameters":{"max_sideways":0}}`,
		`{"algorithm":"random_restart","parameters":{"max_restart":0}}`,
		`{"algorithm":"simulated_annealing","parameters":{"initial_temperature":500,"cooling_rate":0.95}}`,
		`{"algorithm":"genetic","parameters":{"population":2,"iteration":1}}`,
	}

	for i, body := range bodies {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			status, problem := post(t, server, body)
			if status != http.StatusAccepted {
				t.Errorf("status = %d, want 202; problem = %+v", status, problem)
			}
		})
	}
}

// TestUnsetSeedIsRecorded checks that a request without a seed still reports
// the seed it used, which is what makes such a run reproducible afterwards.
func TestUnsetSeedIsRecorded(t *testing.T) {
	server := testServer(t)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/solve",
		strings.NewReader(`{"algorithm":"steepest_ascent"}`))
	request.Header.Set("Content-Type", "application/json")

	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()

	var body struct {
		Seed *int64 `json:"seed"`
	}
	raw, _ := io.ReadAll(response.Body)
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Seed == nil {
		t.Error("response does not report the seed that was used")
	}
}

// TestAlgorithmsEndpoint checks the metadata is complete enough for a client
// to build a request without hardcoding anything.
func TestAlgorithmsEndpoint(t *testing.T) {
	server := testServer(t)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/algorithms", nil)
	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()

	var body algorithmsResponse
	raw, _ := io.ReadAll(response.Body)
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v (body %s)", err, raw)
	}

	if len(body.Algorithms) != len(solver.Algorithms) {
		t.Errorf("described %d algorithms, want %d", len(body.Algorithms), len(solver.Algorithms))
	}
	if body.MagicConstant != 315 {
		t.Errorf("magic_constant = %d, want 315", body.MagicConstant)
	}
	if body.CellCount != 125 {
		t.Errorf("cell_count = %d, want 125", body.CellCount)
	}

	for _, algorithm := range body.Algorithms {
		if algorithm.Name == string(solver.Genetic) {
			if algorithm.AcceptsInitialState {
				t.Error("genetic must not advertise accepting an initial state")
			}
			if algorithm.ProducesSwapLogs {
				t.Error("genetic must not advertise producing swap logs")
			}
		} else if !algorithm.ProducesSwapLogs {
			t.Errorf("%s should produce swap logs", algorithm.Name)
		}
	}
}

// TestNoPanicOnHostileInput throws malformed shapes at the endpoint. None
// may reach the solver, and none may take down the process.
func TestNoPanicOnHostileInput(t *testing.T) {
	server := testServer(t)

	bodies := []string{
		``,
		`null`,
		`[]`,
		`"string"`,
		`{"algorithm":null}`,
		`{"algorithm":123}`,
		`{"algorithm":"steepest_ascent","initial_state":[]}`,
		`{"algorithm":"steepest_ascent","initial_state":null}`,
		`{"algorithm":"steepest_ascent","initial_state":"nope"}`,
		`{"algorithm":"steepest_ascent","parameters":"nope"}`,
		`{"algorithm":"steepest_ascent","parameters":[]}`,
		`{"algorithm":"steepest_ascent","seed":"nope"}`,
		`{"algorithm":"genetic","parameters":{"population":-5,"iteration":-5}}`,
	}

	for i, body := range bodies {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			status, _ := post(t, server, body)
			if status >= 500 {
				t.Errorf("status = %d: hostile input reached an unhandled path", status)
			}
		})
	}
}

func withDuplicate() []int {
	numbers := validState()
	numbers[0] = numbers[1]
	return numbers
}

func withOutOfRange() []int {
	numbers := validState()
	numbers[0] = 999
	return numbers
}

// TestErrorsUseProblemMediaType checks the RFC 9457 media type is set, so
// clients can distinguish an error document from a normal response by
// content type alone.
func TestErrorsUseProblemMediaType(t *testing.T) {
	server := testServer(t)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/solve",
		strings.NewReader(`{"algorithm":"nope"}`))
	request.Header.Set("Content-Type", "application/json")

	response, err := server.App().Test(request, fiberTestConfig)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()

	contentType := response.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/problem+json") {
		t.Errorf("Content-Type = %q, want application/problem+json", contentType)
	}
}

// TestErrorsCarryRequestID checks errors are correlatable with server logs.
func TestErrorsCarryRequestID(t *testing.T) {
	server := testServer(t)

	_, problem := post(t, server, `{"algorithm":"nope"}`)
	if problem == nil {
		t.Fatal("expected a problem document")
	}
	if problem.RequestID == "" {
		t.Error("problem has no request_id, so it cannot be traced to a log line")
	}
}
