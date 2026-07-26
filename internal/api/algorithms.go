package api

import "magic-cube/internal/solver"

// The algorithms endpoint describes the request shape in machine-readable
// form, so a client can build its parameter form from the server rather than
// hardcoding a copy that drifts.

type parameterSpec struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Default      any      `json:"default"`
	Min          *float64 `json:"min,omitempty"`
	Max          *float64 `json:"max,omitempty"`
	ExclusiveMin bool     `json:"exclusive_min,omitempty"`
	ExclusiveMax bool     `json:"exclusive_max,omitempty"`
	Description  string   `json:"description"`
}

type algorithmSpec struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`

	// AcceptsInitialState and ProducesSwapLogs tell a client how to treat
	// this algorithm without special-casing names. The genetic algorithm is
	// false for both: it seeds its own population and, being a population
	// method, has no single trajectory of swaps to replay.
	AcceptsInitialState bool `json:"accepts_initial_state"`
	ProducesSwapLogs    bool `json:"produces_swap_logs"`

	Parameters []parameterSpec `json:"parameters"`
}

type objectiveSpec struct {
	Name        string `json:"name"`
	Default     bool   `json:"default"`
	Min         int    `json:"min"`
	Max         *int   `json:"max"`
	Description string `json:"description"`
}

type algorithmsResponse struct {
	CubeSize      int             `json:"cube_size"`
	CellCount     int             `json:"cell_count"`
	MagicConstant int             `json:"magic_constant"`
	Objectives    []objectiveSpec `json:"objective_functions"`
	Algorithms    []algorithmSpec `json:"algorithms"`
}

func float64Ptr(v float64) *float64 { return &v }

func describeAlgorithms() algorithmsResponse {
	maxViolations := 109

	return algorithmsResponse{
		CubeSize:      solver.Size,
		CellCount:     solver.CellCount,
		MagicConstant: solver.MagicConstant,
		Objectives: []objectiveSpec{
			{
				Name:    string(solver.ViolatedSumCount),
				Default: true,
				Min:     0,
				Max:     &maxViolations,
				Description: "How many of the 109 sums differ from the magic constant. " +
					"Minimised; zero means solved.",
			},
			{
				Name:    string(solver.SumOfDifferences),
				Default: false,
				Min:     0,
				Max:     nil,
				Description: "Total absolute deviation across all 109 sums. Minimised; " +
					"gives a smoother gradient than a plain count, at a much larger range.",
			},
		},
		Algorithms: []algorithmSpec{
			{
				Name:                string(solver.SteepestAscent),
				Label:               "Steepest Ascent Hill Climbing",
				Description:         "Always moves to the best neighbour; stops at the first local optimum. Deterministic, so the seed does not affect it.",
				AcceptsInitialState: true,
				ProducesSwapLogs:    true,
				Parameters:          []parameterSpec{},
			},
			{
				Name:                string(solver.SidewaysMove),
				Label:               "Hill Climbing with Sideways Move",
				Description:         "Steepest ascent that may also take equal-value moves, to cross plateaus. Deterministic.",
				AcceptsInitialState: true,
				ProducesSwapLogs:    true,
				Parameters: []parameterSpec{{
					Name: "max_sideways", Type: "integer", Default: defaultMaxSideways,
					Min: float64Ptr(0),
					Description: "How many equal-value moves may be taken in a row before " +
						"giving up. The counter resets on any strict improvement, so this " +
						"is a consecutive limit, not a total.",
				}},
			},
			{
				Name:                string(solver.RandomRestart),
				Label:               "Random Restart Hill Climbing",
				Description:         "Restarts from a fresh random cube whenever it reaches a local optimum.",
				AcceptsInitialState: true,
				ProducesSwapLogs:    true,
				Parameters: []parameterSpec{{
					Name: "max_restart", Type: "integer", Default: defaultMaxRestart,
					Min: float64Ptr(0),
					Description: "How many restarts are allowed. The search performs this " +
						"many restarts in addition to the initial run.",
				}},
			},
			{
				Name:                string(solver.Stochastic),
				Label:               "Stochastic Hill Climbing",
				Description:         "Samples one random neighbour per step and takes it if it improves.",
				AcceptsInitialState: true,
				ProducesSwapLogs:    true,
				Parameters: []parameterSpec{{
					Name: "max_iteration", Type: "integer", Default: defaultMaxIteration,
					Min:         float64Ptr(1),
					Description: "How many neighbours to sample before stopping.",
				}},
			},
			{
				Name:                string(solver.SimulatedAnnealing),
				Label:               "Simulated Annealing",
				Description:         "Accepts worsening moves with a probability that falls as the temperature cools.",
				AcceptsInitialState: true,
				ProducesSwapLogs:    true,
				Parameters: []parameterSpec{
					{
						Name: "initial_temperature", Type: "number", Default: defaultInitialTemperature,
						Min: float64Ptr(0), ExclusiveMin: true,
						Description: "Starting temperature. Higher values accept more worsening moves early on.",
					},
					{
						Name: "cooling_rate", Type: "number", Default: defaultCoolingRate,
						Min: float64Ptr(0), Max: float64Ptr(1),
						ExclusiveMin: true, ExclusiveMax: true,
						Description: "Per-step decay factor. Must be below 1: at 1 or above the " +
							"temperature never decays and the search would not terminate. " +
							"Values close to 1 run for many more iterations.",
					},
				},
			},
			{
				Name:  string(solver.Genetic),
				Label: "Genetic Algorithm",
				Description: "Evolves a population using fitness-proportionate selection, order " +
					"crossover and swap mutation. Being a population method it has no single " +
					"sequence of swaps, so it returns no trajectory to replay.",
				AcceptsInitialState: false,
				ProducesSwapLogs:    false,
				Parameters: []parameterSpec{
					{
						Name: "population", Type: "integer", Default: defaultPopulation,
						Min:         float64Ptr(2),
						Description: "How many cubes are in each generation.",
					},
					{
						Name: "iteration", Type: "integer", Default: defaultGenerations,
						Min: float64Ptr(1),
						Description: "How many generations to evolve. The search runs all of " +
							"them; it does not stop early on solving.",
					},
				},
			},
		},
	}
}
