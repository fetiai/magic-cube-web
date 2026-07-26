package solver

import "testing"

// runSignature reduces a run to the values that must match for two runs to be
// considered identical: the objective trajectory and the exact moves taken.
func runSignature(logs []int, swaps []SwapPair, final Cube) []int {
	signature := make([]int, 0, len(logs)+len(swaps)*6+n*n*n)
	signature = append(signature, logs...)
	for _, swap := range swaps {
		signature = append(signature, swap.initial_coordinate...)
		signature = append(signature, swap.target_coordinate...)
	}
	signature = append(signature, generate_numbers_from_cube(final)...)
	return signature
}

func signaturesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// signatureFor runs one algorithm under a fresh source seeded with seed.
func signatureFor(t *testing.T, algorithm string, seed int64) []int {
	t.Helper()
	rng := NewRNG(seed)
	cube := generate_cube_from_numbers(goldenInput)

	switch algorithm {
	case "steepest_ascent":
		r := steepest_ascent_hill_climbing(rng, nil, cube, violated_magic_sum_count)
		return runSignature(r.objective_function_logs, r.swap_logs, r.final_state)
	case "sideways_move":
		r := hill_climbing_with_sideways_move(rng, nil, cube, violated_magic_sum_count, 5)
		return runSignature(r.objective_function_logs, r.swap_logs, r.final_state)
	case "random_restart":
		r := random_restart_hill_climbing(rng, nil, cube, violated_magic_sum_count, 1)
		return runSignature(r.objective_function_logs, r.swap_logs, r.final_state)
	case "stochastic":
		r := stochastic_hill_climbing(rng, nil, cube, violated_magic_sum_count, 300)
		return runSignature(r.objective_function_logs, r.swap_logs, r.final_state)
	case "simulated_annealing":
		r := simulated_annealing(rng, nil, cube, violated_magic_sum_count, 100, 0.99)
		return runSignature(r.objective_function_logs, r.swap_logs, r.final_state)
	case "genetic":
		r := genetic_algorithm(rng, nil, violated_magic_sum_count, 12, 5)
		return runSignature(r.objective_value_plot, nil, r.final_best_cube)
	}
	t.Fatalf("unknown algorithm %q", algorithm)
	return nil
}

var allAlgorithms = []string{
	"steepest_ascent", "sideways_move", "random_restart",
	"stochastic", "simulated_annealing", "genetic",
}

// TestSameSeedReproducesRun is the property this whole change exists for.
// The solver previously used the math/rand/v2 package-level functions, which
// are randomly seeded at process start with no way to fix them, so no run
// could ever be reproduced.
func TestSameSeedReproducesRun(t *testing.T) {
	for _, algorithm := range allAlgorithms {
		t.Run(algorithm, func(t *testing.T) {
			want := signatureFor(t, algorithm, 42)

			for run := range 9 {
				got := signatureFor(t, algorithm, 42)
				if !signaturesEqual(got, want) {
					t.Fatalf("run %d with the same seed produced a different result", run+2)
				}
			}
		})
	}
}

// TestDifferentSeedsDiverge checks the seed is actually consulted. The two
// deterministic algorithms are excluded: they only enumerate neighbours in
// order, so their result depends on the input cube alone.
func TestDifferentSeedsDiverge(t *testing.T) {
	stochasticAlgorithms := []string{
		"random_restart", "stochastic", "simulated_annealing", "genetic",
	}

	for _, algorithm := range stochasticAlgorithms {
		t.Run(algorithm, func(t *testing.T) {
			a := signatureFor(t, algorithm, 1)
			b := signatureFor(t, algorithm, 2)

			if signaturesEqual(a, b) {
				t.Error("different seeds produced identical results; the seed is not being used")
			}
		})
	}
}

// TestDeterministicAlgorithmsIgnoreSeed documents that steepest ascent and
// sideways move depend only on the input cube.
func TestDeterministicAlgorithmsIgnoreSeed(t *testing.T) {
	for _, algorithm := range []string{"steepest_ascent", "sideways_move"} {
		t.Run(algorithm, func(t *testing.T) {
			a := signatureFor(t, algorithm, 1)
			b := signatureFor(t, algorithm, 99999)

			if !signaturesEqual(a, b) {
				t.Error("result changed with the seed, but this algorithm only " +
					"enumerates neighbours in order and should not consult it")
			}
		})
	}
}

// TestShuffleProducesPermutation checks the replacement for the old
// Shufflable-based shuffle still yields an arrangement of the same values.
func TestShuffleProducesPermutation(t *testing.T) {
	rng := NewRNG(7)

	for range 100 {
		numbers := copy_numbers(number_list)
		rng.shuffle(numbers)

		if !isPermutation(numbers) {
			t.Fatal("shuffle did not produce a permutation of 1..125")
		}
	}
}

// TestWeightedChoiceRespectsWeights checks selection favours heavier entries
// and never returns an out-of-range index.
func TestWeightedChoiceRespectsWeights(t *testing.T) {
	rng := NewRNG(3)
	weights := []float64{0.01, 0.01, 0.97, 0.01}

	counts := make([]int, len(weights))
	for range 10000 {
		index := rng.weightedChoice(weights)
		if index < 0 || index >= len(weights) {
			t.Fatalf("weightedChoice returned out-of-range index %d", index)
		}
		counts[index]++
	}

	if counts[2] < 9000 {
		t.Errorf("index 2 carries 97%% of the weight but was chosen %d/10000 times", counts[2])
	}
}
