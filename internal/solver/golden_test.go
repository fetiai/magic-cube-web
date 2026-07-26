package solver

import "testing"

// isPermutation reports whether numbers is exactly the values 1..125, each
// used once. Every cube the solver produces must satisfy this; a cube that
// does not is not a magic-cube state at all and its objective value is
// meaningless.
func isPermutation(numbers []int) bool {
	if len(numbers) != n*n*n {
		return false
	}
	seen := make([]bool, n*n*n+1)
	for _, v := range numbers {
		if v < 1 || v > n*n*n || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// TestGoldenSteepestAscent pins the exact behaviour of steepest ascent over a
// fixed input. Steepest ascent only enumerates neighbours in order, so it is
// deterministic and must reproduce these numbers on every run. This is the
// regression net for the extraction and for every later change.
func TestGoldenSteepestAscent(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	result := steepest_ascent_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count)

	if got, want := len(result.swap_logs), 38; got != want {
		t.Errorf("swap_logs length = %d, want %d", got, want)
	}
	if got, want := len(result.objective_function_logs), 39; got != want {
		t.Errorf("objective_function_logs length = %d, want %d", got, want)
	}
	if got, want := result.objective_function_logs[0], 109; got != want {
		t.Errorf("initial objective value = %d, want %d", got, want)
	}
	last := result.objective_function_logs[len(result.objective_function_logs)-1]
	if want := 65; last != want {
		t.Errorf("final objective value = %d, want %d", last, want)
	}
}

// TestGoldenIsDeterministic guards the property the golden test relies on.
func TestGoldenIsDeterministic(t *testing.T) {
	first := steepest_ascent_hill_climbing(testRNG(), nil,
		generate_cube_from_numbers(goldenInput), violated_magic_sum_count)

	for i := range 3 {
		next := steepest_ascent_hill_climbing(testRNG(), nil,
			generate_cube_from_numbers(goldenInput), violated_magic_sum_count)

		if len(next.objective_function_logs) != len(first.objective_function_logs) {
			t.Fatalf("run %d: log length differs from first run", i)
		}
		for j := range first.objective_function_logs {
			if next.objective_function_logs[j] != first.objective_function_logs[j] {
				t.Fatalf("run %d: objective log diverges at index %d", i, j)
			}
		}
		for j := range first.swap_logs {
			a, b := first.swap_logs[j], next.swap_logs[j]
			for k := range 3 {
				if a.initial_coordinate[k] != b.initial_coordinate[k] ||
					a.target_coordinate[k] != b.target_coordinate[k] {
					t.Fatalf("run %d: swap log diverges at index %d", i, j)
				}
			}
		}
	}
}

// TestLogInvariant checks the relationship the front end's scrubber depends
// on: one objective value for the initial state plus one per applied swap.
func TestLogInvariant(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)

	steepest := steepest_ascent_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count)
	sideways := hill_climbing_with_sideways_move(testRNG(), nil, cube, violated_magic_sum_count, 10)
	restart := random_restart_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 2)
	stochastic := stochastic_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 200)
	annealing := simulated_annealing(testRNG(), nil, cube, violated_magic_sum_count, 100, 0.99)

	tests := []struct {
		name string
		logs []int
		swap []SwapPair
	}{
		{"steepest_ascent", steepest.objective_function_logs, steepest.swap_logs},
		{"sideways_move", sideways.objective_function_logs, sideways.swap_logs},
		{"stochastic", stochastic.objective_function_logs, stochastic.swap_logs},
		{"simulated_annealing", annealing.objective_function_logs, annealing.swap_logs},
	}

	for _, tc := range tests {
		if len(tc.logs) != len(tc.swap)+1 {
			t.Errorf("%s: len(objective_logs)=%d, len(swap_logs)=%d; want logs == swaps+1",
				tc.name, len(tc.logs), len(tc.swap))
		}
	}

	// random_restart is deliberately excluded above. A restart replaces the
	// whole cube with a fresh random permutation, which logs an objective
	// value but records no swap, because a restart is a discontinuity that
	// cannot be expressed as a swap of two cells. So it carries one extra
	// objective value per restart performed.
	if got, want := len(restart.objective_function_logs),
		len(restart.swap_logs)+1+restart.restart_iteration; got != want {
		t.Errorf("random_restart: len(objective_logs)=%d, want %d (swaps=%d, restarts=%d)",
			got, want, len(restart.swap_logs), restart.restart_iteration)
	}
}

// TestFinalStateIsPermutation verifies that every algorithm returns a cube
// that is still a permutation of 1..125.
func TestFinalStateIsPermutation(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)

	tests := []struct {
		name  string
		final Cube
	}{
		{"steepest_ascent", steepest_ascent_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count).final_state},
		{"sideways_move", hill_climbing_with_sideways_move(testRNG(), nil, cube, violated_magic_sum_count, 10).final_state},
		{"random_restart", random_restart_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 2).final_state},
		{"stochastic", stochastic_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 200).final_state},
		{"simulated_annealing", simulated_annealing(testRNG(), nil, cube, violated_magic_sum_count, 100, 0.99).final_state},
	}

	for _, tc := range tests {
		if !isPermutation(generate_numbers_from_cube(tc.final)) {
			t.Errorf("%s: final_state is not a permutation of 1..%d", tc.name, n*n*n)
		}
	}
}

// TestObjectiveFunctions checks the two objectives against a known state.
func TestObjectiveFunctions(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)

	if got, want := violated_magic_sum_count(cube), 109; got != want {
		t.Errorf("violated_magic_sum_count = %d, want %d", got, want)
	}
	if got := sum_of_magic_sum_differences(cube); got <= 0 {
		t.Errorf("sum_of_magic_sum_differences = %d, want > 0", got)
	}
	if got, want := len(get_all_cube_sum(cube)), 109; got != want {
		t.Errorf("get_all_cube_sum returned %d sums, want %d", got, want)
	}
}

// TestCubeRoundTrip verifies the flat<->3D conversion is lossless and uses
// the index ordering i*25 + j*5 + k that the wire format depends on.
func TestCubeRoundTrip(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	got := generate_numbers_from_cube(cube)

	for i := range goldenInput {
		if got[i] != goldenInput[i] {
			t.Fatalf("round trip differs at index %d: got %d, want %d", i, got[i], goldenInput[i])
		}
	}

	for i := range n {
		for j := range n {
			for k := range n {
				if cube[i][j][k] != goldenInput[i*n*n+j*n+k] {
					t.Fatalf("index formula broken at [%d][%d][%d]", i, j, k)
				}
			}
		}
	}
}
