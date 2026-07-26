package api

import (
	"encoding/json"
	"fmt"

	"magic-cube/internal/solver"
)

// SolveRequest is the wire form of a solve submission.
//
// Fields are pointers or json.RawMessage where "absent" must be told apart
// from "zero", because zero is a meaningful value for most parameters and
// silently substituting a default would hide a client mistake.
type SolveRequest struct {
	Algorithm    *string          `json:"algorithm"`
	Objective    *string          `json:"objective_function"`
	InitialState []int            `json:"initial_state"`
	Seed         *int64           `json:"seed"`
	Parameters   *json.RawMessage `json:"parameters"`
}

// solveParameters mirrors the per-algorithm tuning block. DisallowUnknown-
// Fields is used when decoding it, so a typo is rejected rather than
// silently replaced by a default.
type solveParameters struct {
	MaxSideways        *int     `json:"max_sideways"`
	MaxRestart         *int     `json:"max_restart"`
	MaxIteration       *int     `json:"max_iteration"`
	InitialTemperature *float64 `json:"initial_temperature"`
	CoolingRate        *float64 `json:"cooling_rate"`
	Population         *int     `json:"population"`
	Generations        *int     `json:"iteration"`
}

// Defaults, taken from the values the original harness ran with, so the API
// reproduces the recorded behaviour out of the box.
const (
	defaultMaxSideways        = 10
	defaultMaxRestart         = 10
	defaultMaxIteration       = 10000
	defaultInitialTemperature = 10000.0
	defaultCoolingRate        = 0.9999
	defaultPopulation         = 25
	defaultGenerations        = 10
)

func algorithmNames() []string {
	names := make([]string, len(solver.Algorithms))
	for i, a := range solver.Algorithms {
		names[i] = string(a)
	}
	return names
}

func objectiveNames() []string {
	names := make([]string, len(solver.Objectives))
	for i, o := range solver.Objectives {
		names[i] = string(o)
	}
	return names
}

// Validate turns a wire request into a solver request, or explains exactly
// why it cannot.
//
// Every rule here guards a concrete failure in the solver rather than being
// defensive for its own sake: the solver performs no validation, returns no
// errors, and will panic, loop forever, or silently produce meaningless
// output when given input it does not expect. Validation happens up front,
// before a job is queued, so clients learn immediately.
func Validate(request *SolveRequest) (solver.Request, *Problem) {
	var out solver.Request

	if request.Algorithm == nil {
		return out, errMissingField("algorithm")
	}
	algorithm := solver.Algorithm(*request.Algorithm)
	if !algorithm.Valid() {
		return out, errUnknownAlgorithm(*request.Algorithm, algorithmNames())
	}
	out.Algorithm = algorithm

	out.Objective = solver.ViolatedSumCount
	if request.Objective != nil {
		objective := solver.Objective(*request.Objective)
		if !objective.Valid() {
			return out, errUnknownObjective(*request.Objective, objectiveNames())
		}
		out.Objective = objective
	}

	if problem := validateInitialState(request, algorithm, &out); problem != nil {
		return out, problem
	}

	// An unset seed means "pick one", but the chosen value is recorded in the
	// result so the run stays reproducible.
	if request.Seed != nil {
		out.Seed = *request.Seed
	} else {
		out.Seed = randomSeed()
	}

	parameters, problem := decodeParameters(request.Parameters)
	if problem != nil {
		return out, problem
	}
	if problem := validateParameters(algorithm, parameters, &out.Params); problem != nil {
		return out, problem
	}

	return out, nil
}

func validateInitialState(request *SolveRequest, algorithm solver.Algorithm, out *solver.Request) *Problem {
	if request.InitialState == nil {
		if algorithm.TakesInitialState() {
			out.InitialState = solver.RandomState(randomSeed())
		}
		return nil
	}

	// The genetic algorithm seeds its own population and has no way to use a
	// supplied cube. Accepting and ignoring it would mislead the caller into
	// thinking their starting point mattered.
	if !algorithm.TakesInitialState() {
		return badRequest(CodeInvalidCombination,
			"This algorithm does not accept an initial state").
			withDetail("the %s algorithm generates its own population and ignores "+
				"initial_state; omit the field", algorithm).
			withField("initial_state", "not_applicable", nil)
	}

	if len(request.InitialState) != solver.CellCount {
		return badRequest(CodeInvalidStateLength,
			"initial_state has the wrong length").
			withDetail("expected exactly %d values, got %d",
				solver.CellCount, len(request.InitialState)).
			withField("initial_state", "wrong_length", len(request.InitialState))
	}

	if problem := checkPermutation(request.InitialState); problem != nil {
		return problem
	}

	out.InitialState = request.InitialState
	return nil
}

// checkPermutation explains precisely which values are wrong, because
// "invalid permutation" alone is not actionable for a 125-element array.
func checkPermutation(numbers []int) *Problem {
	problem := badRequest(CodeInvalidPermutation,
		"initial_state is not a valid permutation")

	seen := make([]int, solver.CellCount+1)
	var outOfRange []int

	for _, value := range numbers {
		if value < 1 || value > solver.CellCount {
			outOfRange = append(outOfRange, value)
			continue
		}
		seen[value]++
	}

	if len(outOfRange) > 0 {
		return problem.
			withDetail("values must be between 1 and %d; found %v",
				solver.CellCount, truncate(outOfRange)).
			withField("initial_state", "value_out_of_range", truncate(outOfRange))
	}

	var duplicates, missing []int
	for value := 1; value <= solver.CellCount; value++ {
		switch {
		case seen[value] > 1:
			duplicates = append(duplicates, value)
		case seen[value] == 0:
			missing = append(missing, value)
		}
	}

	if len(duplicates) == 0 && len(missing) == 0 {
		return nil
	}

	return problem.
		withDetail("each value 1..%d must appear exactly once; duplicated %v, missing %v",
			solver.CellCount, truncate(duplicates), truncate(missing)).
		withField("initial_state", "not_a_permutation",
			map[string][]int{"duplicated": truncate(duplicates), "missing": truncate(missing)})
}

// truncate keeps error payloads readable when many values are wrong.
func truncate(values []int) []int {
	const limit = 10
	if len(values) <= limit {
		return values
	}
	return values[:limit]
}

func decodeParameters(raw *json.RawMessage) (solveParameters, *Problem) {
	var parameters solveParameters
	if raw == nil || len(*raw) == 0 {
		return parameters, nil
	}

	decoder := json.NewDecoder(newBytesReader(*raw))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&parameters); err != nil {
		if field, ok := unknownFieldName(err); ok {
			return parameters, badRequest(CodeUnknownParameter,
				"Unrecognised parameter").
				withDetail("%q is not a parameter of any algorithm; a typo here would "+
					"otherwise be silently replaced by a default", field).
				withField("parameters."+field, "unknown", nil)
		}
		return parameters, errMalformedJSON(err.Error())
	}
	return parameters, nil
}

// validateParameters checks the tuning values for the chosen algorithm and
// fills in defaults for those left unset.
func validateParameters(algorithm solver.Algorithm, in solveParameters, out *solver.Params) *Problem {
	switch algorithm {
	case solver.SteepestAscent:
		// No tuning parameters.

	case solver.SidewaysMove:
		value := valueOr(in.MaxSideways, defaultMaxSideways)
		// A negative budget makes the loop exit immediately, producing a run
		// indistinguishable from one that found a local optimum at once. The
		// old front end defaulted these to -1 meaning "unset", which is why
		// this is rejected loudly rather than treated as zero.
		if value < 0 {
			return outOfRange("max_sideways", value, "must be zero or greater")
		}
		out.MaxSideways = &value

	case solver.RandomRestart:
		value := valueOr(in.MaxRestart, defaultMaxRestart)
		if value < 0 {
			return outOfRange("max_restart", value, "must be zero or greater")
		}
		out.MaxRestart = &value

	case solver.Stochastic:
		value := valueOr(in.MaxIteration, defaultMaxIteration)
		if value < 1 {
			return outOfRange("max_iteration", value, "must be at least 1")
		}
		out.MaxIteration = &value

	case solver.SimulatedAnnealing:
		temperature := valueOr(in.InitialTemperature, defaultInitialTemperature)
		if temperature <= 0 {
			return outOfRange("initial_temperature", temperature, "must be greater than 0")
		}
		out.InitialTemperature = &temperature

		rate := valueOr(in.CoolingRate, defaultCoolingRate)
		// At a rate of 1 or more the temperature never decays, so the loop's
		// only exit condition is never reached and the run never terminates.
		if rate <= 0 || rate >= 1 {
			return outOfRange("cooling_rate", rate,
				"must be greater than 0 and less than 1; at 1 or above the "+
					"temperature never decays and the search would not terminate")
		}
		out.CoolingRate = &rate

	case solver.Genetic:
		population := valueOr(in.Population, defaultPopulation)
		// A population of zero divides by zero when averaging; one leaves
		// nothing to breed with.
		if population < 2 {
			return outOfRange("population", population, "must be at least 2")
		}
		out.Population = &population

		generations := valueOr(in.Generations, defaultGenerations)
		if generations < 1 {
			return outOfRange("iteration", generations, "must be at least 1")
		}
		out.Generations = &generations
	}

	return rejectInapplicable(algorithm, in)
}

// rejectInapplicable refuses parameters belonging to a different algorithm.
// Accepting them silently would let a caller believe a setting took effect.
func rejectInapplicable(algorithm solver.Algorithm, in solveParameters) *Problem {
	type entry struct {
		name  string
		given bool
		owner solver.Algorithm
	}

	for _, e := range []entry{
		{"max_sideways", in.MaxSideways != nil, solver.SidewaysMove},
		{"max_restart", in.MaxRestart != nil, solver.RandomRestart},
		{"max_iteration", in.MaxIteration != nil, solver.Stochastic},
		{"initial_temperature", in.InitialTemperature != nil, solver.SimulatedAnnealing},
		{"cooling_rate", in.CoolingRate != nil, solver.SimulatedAnnealing},
		{"population", in.Population != nil, solver.Genetic},
		{"iteration", in.Generations != nil, solver.Genetic},
	} {
		if e.given && e.owner != algorithm {
			return badRequest(CodeInvalidCombination,
				"Parameter does not apply to this algorithm").
				withDetail("%q applies to the %s algorithm, not %s",
					e.name, e.owner, algorithm).
				withField("parameters."+e.name, "not_applicable", nil)
		}
	}
	return nil
}

func outOfRange(field string, value any, requirement string) *Problem {
	return badRequest(CodeParameterOutOfRange, "Parameter is out of range").
		withDetail("%s %s, got %v", field, requirement, value).
		withField("parameters."+field, "out_of_range", value)
}

func valueOr[T any](pointer *T, fallback T) T {
	if pointer == nil {
		return fallback
	}
	return *pointer
}

// unknownFieldName extracts the offending key from encoding/json's
// DisallowUnknownFields error, which is only reported as a message.
func unknownFieldName(err error) (string, bool) {
	const prefix = "json: unknown field "
	message := err.Error()
	if len(message) <= len(prefix) || message[:len(prefix)] != prefix {
		return "", false
	}
	var name string
	if _, scanErr := fmt.Sscanf(message[len(prefix):], "%q", &name); scanErr != nil {
		return "", false
	}
	return name, true
}
