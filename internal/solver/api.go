package solver

import (
	"context"
	"errors"
	"fmt"
)

// This file is the package's exported surface. Everything else keeps the
// original snake_case internals; callers outside the package work in terms
// of the types here.

// Size is the cube edge length. It is fixed at compile time.
const Size = n

// CellCount is the number of cells in a cube, and the length of the flat
// state array used as the wire format.
const CellCount = n * n * n

// MagicConstant is the value every row, column, pillar and diagonal must sum
// to for the cube to be solved.
var MagicConstant = magic_constant

// Algorithm names one of the six search strategies.
type Algorithm string

const (
	SteepestAscent     Algorithm = "steepest_ascent"
	SidewaysMove       Algorithm = "sideways_move"
	RandomRestart      Algorithm = "random_restart"
	Stochastic         Algorithm = "stochastic"
	SimulatedAnnealing Algorithm = "simulated_annealing"
	Genetic            Algorithm = "genetic"
)

// Algorithms lists every supported algorithm in a stable order.
var Algorithms = []Algorithm{
	SteepestAscent, SidewaysMove, RandomRestart,
	Stochastic, SimulatedAnnealing, Genetic,
}

// Objective names one of the two objective functions. Both are minimised,
// and zero means solved.
type Objective string

const (
	// ViolatedSumCount counts how many of the 109 sums differ from the magic
	// constant. Its range is 0..109.
	ViolatedSumCount Objective = "violated_magic_sum_count"

	// SumOfDifferences totals the absolute deviation across all 109 sums. It
	// gives a smoother gradient than a plain count, at a much larger range.
	SumOfDifferences Objective = "sum_of_magic_sum_differences"
)

// Objectives lists every supported objective in a stable order.
var Objectives = []Objective{ViolatedSumCount, SumOfDifferences}

// Valid reports whether a is a supported algorithm.
func (a Algorithm) Valid() bool {
	for _, known := range Algorithms {
		if a == known {
			return true
		}
	}
	return false
}

// Valid reports whether o is a supported objective.
func (o Objective) Valid() bool {
	for _, known := range Objectives {
		if o == known {
			return true
		}
	}
	return false
}

// TakesInitialState reports whether the algorithm accepts a starting cube.
// The genetic algorithm does not: it seeds its own random population.
func (a Algorithm) TakesInitialState() bool { return a != Genetic }

// ProducesSwapLogs reports whether the algorithm yields a move-by-move
// trajectory that can be replayed as an animation. The genetic algorithm
// does not: it is a population method with no single sequence of swaps.
func (a Algorithm) ProducesSwapLogs() bool { return a != Genetic }

func (o Objective) function() ObjectiveFunction {
	if o == SumOfDifferences {
		return sum_of_magic_sum_differences
	}
	return violated_magic_sum_count
}

// Params carries the tuning values for whichever algorithm was chosen.
// Fields are pointers so an unset value is distinguishable from a zero one,
// which matters because zero is meaningful for most of them.
type Params struct {
	MaxSideways        *int
	MaxRestart         *int
	MaxIteration       *int
	InitialTemperature *float64
	CoolingRate        *float64
	Population         *int
	Generations        *int
}

// Request fully describes a run. The same Request always produces the same
// Result, which is what makes results reproducible.
type Request struct {
	Algorithm Algorithm
	Objective Objective
	// InitialState is a flat CellCount-element permutation of 1..CellCount.
	// It is ignored by the genetic algorithm.
	InitialState []int
	Seed         int64
	Params       Params
}

// Swap is one move: the two cell coordinates whose values were exchanged.
// It marshals as a pair of [x,y,z] triples rather than an object, because
// that is the shape consumers replay.
type Swap [2][3]int

// Details carries the fields specific to one algorithm. Everything is
// omitted unless the algorithm in question produces it.
type Details struct {
	MaxSideways *int `json:"max_sideways,omitempty"`

	MaxRestart          *int    `json:"max_restart,omitempty"`
	RestartIteration    *int    `json:"restart_iteration,omitempty"`
	TotalIteration      *int    `json:"total_iteration,omitempty"`
	IterationPerRestart []int   `json:"iteration_per_restart,omitempty"`
	RestartBoundaries   []int   `json:"restart_boundaries,omitempty"`
	RestartStates       [][]int `json:"restart_states,omitempty"`

	MaxIteration *int `json:"max_iteration,omitempty"`

	StuckIteration  *int      `json:"stuck_iteration,omitempty"`
	NotChanged      *int      `json:"not_changed,omitempty"`
	ProbabilityPlot []float64 `json:"probability_plot,omitempty"`

	Population        *int  `json:"population,omitempty"`
	Generations       *int  `json:"generations,omitempty"`
	InitialBestValue  *int  `json:"initial_best_value,omitempty"`
	FinalBestValue    *int  `json:"final_best_value,omitempty"`
	AvgObjectiveValue []int `json:"avg_objective_value,omitempty"`
}

// Result is the unified outcome of a run. The underlying algorithms each
// return their own struct with no common interface and inconsistent field
// names; this is where those differences are reconciled so consumers see
// one shape.
type Result struct {
	Algorithm Algorithm `json:"algorithm"`
	Objective Objective `json:"objective_function"`
	Seed      int64     `json:"seed"`

	InitialState []int `json:"initial_state"`
	FinalState   []int `json:"final_state"`

	ObjectiveLogs []int `json:"objective_function_logs"`
	// SwapLogs is nil, not empty, for algorithms that produce no trajectory.
	// The distinction matters: empty would mean "solved without moving".
	SwapLogs []Swap `json:"swap_logs"`

	InitialValue int  `json:"initial_objective_value"`
	FinalValue   int  `json:"final_objective_value"`
	Solved       bool `json:"solved"`
	Iteration    int  `json:"iteration"`
	DurationMS   int  `json:"duration_ms"`

	Details Details `json:"details"`
}

// ErrCancelled is returned when the context ended before the run finished.
var ErrCancelled = errors.New("solver: run cancelled")

func intPtr(v int) *int { return &v }

func toSwaps(pairs []SwapPair) []Swap {
	swaps := make([]Swap, len(pairs))
	for i, pair := range pairs {
		swaps[i] = Swap{
			{pair.initial_coordinate[0], pair.initial_coordinate[1], pair.initial_coordinate[2]},
			{pair.target_coordinate[0], pair.target_coordinate[1], pair.target_coordinate[2]},
		}
	}
	return swaps
}

// RandomState returns a fresh random permutation of 1..CellCount, seeded
// from seed so the generated start is itself reproducible.
func RandomState(seed int64) []int {
	return generate_random_numbers(NewRNG(seed))
}

// IsPermutation reports whether numbers is exactly the values 1..CellCount,
// each appearing once. Anything else is not a cube state, and running the
// solver on it yields meaningless sums rather than an error.
func IsPermutation(numbers []int) bool {
	if len(numbers) != CellCount {
		return false
	}
	seen := make([]bool, CellCount+1)
	for _, value := range numbers {
		if value < 1 || value > CellCount || seen[value] {
			return false
		}
		seen[value] = true
	}
	return true
}

// Run executes one search and returns the unified result.
//
// It assumes the request has already been validated; see the api package for
// the rules. Running with unvalidated input can panic or loop forever, which
// is why validation is a precondition rather than something Run repeats.
func Run(ctx context.Context, request Request) (*Result, error) {
	return RunWithProgress(ctx, request, nil)
}

// RunWithProgress is Run with periodic progress reporting. onProgress is
// called from the goroutine running the search, so it must not block.
func RunWithProgress(ctx context.Context, request Request, onProgress ProgressFunc) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, ErrCancelled
	}

	control := newRunControl(ctx, onProgress, boundOf(request))
	rng := NewRNG(request.Seed)
	objective := request.Objective.function()

	initial := request.InitialState
	if !request.Algorithm.TakesInitialState() {
		initial = nil
	}

	var cube Cube
	if initial != nil {
		cube = generate_cube_from_numbers(initial)
	}

	result := &Result{
		Algorithm: request.Algorithm,
		Objective: request.Objective,
		Seed:      request.Seed,
	}

	switch request.Algorithm {
	case SteepestAscent:
		r := steepest_ascent_hill_climbing(rng, control, cube, objective)
		fillCommon(result, r.objective_function_logs, r.swap_logs, r.initial_state, r.final_state, r.time)
		result.Iteration = r.iteration

	case SidewaysMove:
		r := hill_climbing_with_sideways_move(rng, control, cube, objective, *request.Params.MaxSideways)
		fillCommon(result, r.objective_function_logs, r.swap_logs, r.initial_state, r.final_state, r.time)
		result.Iteration = r.iteration
		result.Details.MaxSideways = intPtr(r.max_sideways)

	case RandomRestart:
		r := random_restart_hill_climbing(rng, control, cube, objective, *request.Params.MaxRestart)
		fillCommon(result, r.objective_function_logs, r.swap_logs, r.initial_state, r.final_state, r.time)
		result.Iteration = r.total_iteration
		result.Details.MaxRestart = intPtr(r.max_restart)
		result.Details.RestartIteration = intPtr(r.restart_iteration)
		result.Details.TotalIteration = intPtr(r.total_iteration)
		result.Details.IterationPerRestart = r.iteration_per_restart
		result.Details.RestartBoundaries = r.restart_boundaries
		result.Details.RestartStates = r.restart_states

	case Stochastic:
		r := stochastic_hill_climbing(rng, control, cube, objective, *request.Params.MaxIteration)
		fillCommon(result, r.objective_function_logs, r.swap_logs, r.initial_state, r.final_state, r.time)
		result.Iteration = r.iteration
		result.Details.MaxIteration = intPtr(r.max_iteration)

	case SimulatedAnnealing:
		r := simulated_annealing(rng, control, cube, objective,
			*request.Params.InitialTemperature, *request.Params.CoolingRate)
		fillCommon(result, r.objective_function_logs, r.swap_logs, r.initial_state, r.final_state, r.time)
		// Annealing never stores an iteration count; the probability plot
		// gains one entry per loop iteration, so its length is the count.
		result.Iteration = len(r.probability_plot)
		result.Details.StuckIteration = intPtr(r.stuck_iteration)
		result.Details.NotChanged = intPtr(r.not_changed)
		result.Details.ProbabilityPlot = r.probability_plot

	case Genetic:
		r := genetic_algorithm(rng, control, objective,
			*request.Params.Population, *request.Params.Generations)
		result.InitialState = generate_numbers_from_cube(r.initial_best_cube)
		result.FinalState = generate_numbers_from_cube(r.final_best_cube)
		result.ObjectiveLogs = r.objective_value_plot
		result.SwapLogs = nil // a population method has no swap trajectory
		result.DurationMS = r.time
		result.Iteration = r.iteration
		result.InitialValue = r.initial_best_value
		result.FinalValue = r.final_best_value
		result.Details.Population = intPtr(r.population)
		result.Details.Generations = intPtr(r.iteration)
		result.Details.InitialBestValue = intPtr(r.initial_best_value)
		result.Details.FinalBestValue = intPtr(r.final_best_value)
		result.Details.AvgObjectiveValue = r.avg_objective_value

	default:
		return nil, fmt.Errorf("solver: unknown algorithm %q", request.Algorithm)
	}

	// A cancelled run is reported as cancelled rather than as a result. The
	// partial trajectory it collected is real, but presenting it as a
	// finished search would misrepresent what happened.
	if control.wasCancelled() {
		return nil, ErrCancelled
	}

	result.Solved = result.FinalValue == 0

	if err := validateResult(result); err != nil {
		return nil, err
	}
	return result, nil
}

// boundOf reports the iteration count a run is bounded by, or zero when it
// has no bound. Steepest ascent and sideways move stop at a local optimum,
// so no denominator exists and progress can only be indeterminate.
func boundOf(request Request) int {
	switch request.Algorithm {
	case Stochastic:
		if request.Params.MaxIteration != nil {
			return *request.Params.MaxIteration
		}
	case Genetic:
		if request.Params.Generations != nil {
			return *request.Params.Generations
		}
	case RandomRestart:
		if request.Params.MaxRestart != nil {
			return *request.Params.MaxRestart + 1
		}
	}
	return 0
}

func fillCommon(result *Result, logs []int, swaps []SwapPair, initial, final Cube, durationMS int) {
	result.InitialState = generate_numbers_from_cube(initial)
	result.FinalState = generate_numbers_from_cube(final)
	result.ObjectiveLogs = logs
	result.SwapLogs = toSwaps(swaps)
	result.DurationMS = durationMS
	if len(logs) > 0 {
		result.InitialValue = logs[0]
		result.FinalValue = logs[len(logs)-1]
	}
}

// validateResult catches a corrupt result before it reaches a consumer.
// Serving a cube that is not a valid arrangement, or a trajectory whose
// lengths do not line up, is worse than failing: it desynchronises any
// replay silently.
func validateResult(result *Result) error {
	if !IsPermutation(result.FinalState) {
		return fmt.Errorf("solver: final state is not a permutation of 1..%d", CellCount)
	}
	if result.InitialState != nil && !IsPermutation(result.InitialState) {
		return fmt.Errorf("solver: initial state is not a permutation of 1..%d", CellCount)
	}

	if result.SwapLogs == nil {
		return nil
	}

	// Every objective value after the first corresponds to either a swap or,
	// for random restart, a jump to a fresh random cube.
	restarts := len(result.Details.RestartBoundaries)
	if want := len(result.SwapLogs) + restarts + 1; len(result.ObjectiveLogs) != want {
		return fmt.Errorf(
			"solver: objective log has %d entries, expected %d (%d swaps + %d restarts + 1)",
			len(result.ObjectiveLogs), want, len(result.SwapLogs), restarts)
	}
	return nil
}
