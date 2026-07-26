package api

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"

	"magic-cube/internal/jobs"
	"magic-cube/internal/solver"
)

// resultResponse is the full outcome of a run.
type resultResponse struct {
	JobID     string           `json:"job_id"`
	Algorithm solver.Algorithm `json:"algorithm"`
	Objective solver.Objective `json:"objective_function"`
	Seed      int64            `json:"seed"`

	Summary summaryBody `json:"summary"`

	InitialState []int `json:"initial_state"`
	FinalState   []int `json:"final_state"`

	ObjectiveLogs []int `json:"objective_function_logs"`

	// SwapLogs is null, not empty, for the genetic algorithm. It is a
	// population method with no single trajectory of swaps, and an empty
	// array would claim it solved the cube without moving.
	SwapLogs []solver.Swap `json:"swap_logs"`

	Details solver.Details `json:"details"`

	// Downsampled reports whether any series was thinned to satisfy
	// max_points. When true the objective log no longer lines up with the
	// swap log, so a client replaying the search must request the full
	// series instead.
	Downsampled bool           `json:"downsampled"`
	SeriesSizes map[string]int `json:"original_series_lengths,omitempty"`
}

type summaryBody struct {
	InitialObjectiveValue int  `json:"initial_objective_value"`
	FinalObjectiveValue   int  `json:"final_objective_value"`
	Solved                bool `json:"solved"`
	Iteration             int  `json:"iteration"`
	DurationMS            int  `json:"duration_ms"`
	SwapCount             int  `json:"swap_count"`
}

// defaultMaxPoints bounds series length by default. Annealing at a cooling
// rate near 1 produces tens of thousands of probability samples, which is
// megabytes of JSON that no chart can render distinctly anyway.
const defaultMaxPoints = 5000

// parseMaxPoints reads the ?max_points bound. Zero means unlimited.
func parseMaxPoints(c fiber.Ctx) int {
	raw := c.Query("max_points")
	if raw == "" {
		return defaultMaxPoints
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return defaultMaxPoints
	}
	return value
}

func buildResultResponse(snapshot jobs.Snapshot, result *solver.Result, maxPoints int) resultResponse {
	response := resultResponse{
		JobID:     snapshot.ID,
		Algorithm: result.Algorithm,
		Objective: result.Objective,
		Seed:      result.Seed,
		Summary: summaryBody{
			InitialObjectiveValue: result.InitialValue,
			FinalObjectiveValue:   result.FinalValue,
			Solved:                result.Solved,
			Iteration:             result.Iteration,
			DurationMS:            result.DurationMS,
			SwapCount:             len(result.SwapLogs),
		},
		InitialState:  result.InitialState,
		FinalState:    result.FinalState,
		ObjectiveLogs: result.ObjectiveLogs,
		SwapLogs:      result.SwapLogs,
		Details:       result.Details,
	}

	if maxPoints <= 0 {
		return response
	}

	sizes := map[string]int{}

	// Swap logs are never thinned. They are the move list a client replays;
	// dropping entries would desynchronise the cube from the chart and
	// silently corrupt the animation.
	if downsampled, original := downsampleInts(result.ObjectiveLogs, maxPoints); original > 0 {
		response.ObjectiveLogs = downsampled
		sizes["objective_function_logs"] = original
	}
	if downsampled, original := downsampleFloats(result.Details.ProbabilityPlot, maxPoints); original > 0 {
		response.Details.ProbabilityPlot = downsampled
		sizes["probability_plot"] = original
	}
	if downsampled, original := downsampleInts(result.Details.AvgObjectiveValue, maxPoints); original > 0 {
		response.Details.AvgObjectiveValue = downsampled
		sizes["avg_objective_value"] = original
	}

	if len(sizes) > 0 {
		response.Downsampled = true
		response.SeriesSizes = sizes
	}
	return response
}

// downsampleInts thins a series to at most limit points, keeping the first
// and last so the endpoints a reader cares about are exact. It returns the
// original length only when it actually thinned.
func downsampleInts(series []int, limit int) ([]int, int) {
	if len(series) <= limit {
		return series, 0
	}

	out := make([]int, 0, limit)
	step := float64(len(series)-1) / float64(limit-1)
	for i := range limit {
		out = append(out, series[int(float64(i)*step)])
	}
	out[limit-1] = series[len(series)-1]
	return out, len(series)
}

func downsampleFloats(series []float64, limit int) ([]float64, int) {
	if len(series) <= limit {
		return series, 0
	}

	out := make([]float64, 0, limit)
	step := float64(len(series)-1) / float64(limit-1)
	for i := range limit {
		out = append(out, series[int(float64(i)*step)])
	}
	out[limit-1] = series[len(series)-1]
	return out, len(series)
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func optionalTime(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	formatted := formatTime(t)
	return &formatted
}
