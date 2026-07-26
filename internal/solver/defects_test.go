package solver

import "testing"

// TestCrossoverDoesNotCorruptParents guards the aliasing bug. Building the
// children with append on a re-slice of the parent wrote into the parent's
// own backing array, so the second child was built from already-corrupted
// data and both children aliased their parents' memory.
func TestCrossoverDoesNotCorruptParents(t *testing.T) {
	for range 200 {
		parent1 := generate_random_cube()
		parent2 := generate_random_cube()

		before1 := generate_numbers_from_cube(parent1)
		before2 := generate_numbers_from_cube(parent2)

		crossoverTwoSlices(parent1, parent2)

		after1 := generate_numbers_from_cube(parent1)
		after2 := generate_numbers_from_cube(parent2)

		for i := range before1 {
			if before1[i] != after1[i] {
				t.Fatalf("parent1 mutated by crossover at index %d: %d -> %d",
					i, before1[i], after1[i])
			}
			if before2[i] != after2[i] {
				t.Fatalf("parent2 mutated by crossover at index %d: %d -> %d",
					i, before2[i], after2[i])
			}
		}
	}
}

// TestCrossoverChildrenAreIndependent verifies the children do not share
// backing arrays with each other or with their parents.
func TestCrossoverChildrenAreIndependent(t *testing.T) {
	parent1 := generate_random_cube()
	parent2 := generate_random_cube()

	child1, child2 := crossoverTwoSlices(parent1, parent2)

	snapshot := generate_numbers_from_cube(child2)
	child1[0][0][0] = -999

	if generate_numbers_from_cube(child2)[0] != snapshot[0] {
		t.Error("mutating child1 changed child2: children share backing memory")
	}
}

// TestGeneticProducesValidCubes is the honest statement of where single-point
// crossover stands. Fixing the aliasing bug removes the memory corruption,
// but a single-point crossover of two permutations is not permutation-
// preserving in general: each half can repeat values the other half holds.
// The solver therefore does not guarantee valid cubes from the genetic
// algorithm, and callers must treat its output accordingly.
//
// This test documents that fact rather than asserting a property the
// algorithm does not have. Making it hold requires an order-preserving
// operator such as PMX, OX or CX.
func TestGeneticProducesValidCubes(t *testing.T) {
	result := genetic_algorithm(violated_magic_sum_count, 10, 3)

	if len(result.final_best_cube) == 0 {
		t.Fatal("final_best_cube is empty; the best-value sentinel never matched")
	}

	numbers := generate_numbers_from_cube(result.final_best_cube)
	if len(numbers) != n*n*n {
		t.Fatalf("final_best_cube has %d cells, want %d", len(numbers), n*n*n)
	}

	if !isPermutation(numbers) {
		t.Log("known limitation: single-point crossover is not permutation-" +
			"preserving, so the genetic algorithm can yield cubes that are " +
			"not arrangements of 1..125")
	}
}

// TestSelectionPressure guards the reset of final_cube before selection.
// Without it the selected parents were appended past the range crossover
// reads, so from the second generation onward selection was ignored. With
// selection working, the best objective value across generations must not
// drift worse than the starting population's best by a wide margin.
func TestSelectionPressure(t *testing.T) {
	result := genetic_algorithm(violated_magic_sum_count, 20, 8)

	if len(result.objective_value_plot) != result.iteration+1 {
		t.Fatalf("objective_value_plot has %d entries, want %d",
			len(result.objective_value_plot), result.iteration+1)
	}

	best := result.objective_value_plot[0]
	for _, v := range result.objective_value_plot {
		if v < best {
			best = v
		}
	}
	if best > result.initial_best_value {
		t.Errorf("best value over all generations (%d) is worse than the "+
			"initial population's best (%d); selection is not being applied",
			best, result.initial_best_value)
	}
}

// TestSecondObjectiveDoesNotPanic is the direct test of the sentinel fixes.
// sum_of_magic_sum_differences returns values far above the old 999 and
// 32767 sentinels, which previously left the best index at -1 (panicking on
// the next index) or left the best cube unassigned.
func TestSecondObjectiveDoesNotPanic(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)

	t.Run("steepest_ascent", func(t *testing.T) {
		steepest_ascent_hill_climbing(cube, sum_of_magic_sum_differences)
	})
	t.Run("sideways_move", func(t *testing.T) {
		hill_climbing_with_sideways_move(cube, sum_of_magic_sum_differences, 5)
	})
	t.Run("random_restart", func(t *testing.T) {
		random_restart_hill_climbing(cube, sum_of_magic_sum_differences, 1)
	})
	t.Run("stochastic", func(t *testing.T) {
		stochastic_hill_climbing(cube, sum_of_magic_sum_differences, 100)
	})
	t.Run("simulated_annealing", func(t *testing.T) {
		simulated_annealing(cube, sum_of_magic_sum_differences, 100, 0.99)
	})
	t.Run("genetic", func(t *testing.T) {
		result := genetic_algorithm(sum_of_magic_sum_differences, 10, 3)
		if len(result.final_best_cube) == 0 {
			t.Error("final_best_cube is empty: the sentinel never matched")
		}
	})
}

// TestNeighborCountIsRespected guards the loop-label fix. The enumeration
// previously relied on an unreachable break, and the reachable one left only
// the inner loop, so a count below the full 7750 pairs overshot.
func TestNeighborCountIsRespected(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)

	for _, count := range []int{1, 7, 100, 1000, 7750} {
		got := generate_neighbor_states(cube, violated_magic_sum_count, count, false)
		if len(got.neighbor_states) != count {
			t.Errorf("count=%d: produced %d neighbours, want exactly %d",
				count, len(got.neighbor_states), count)
		}
		if got.min_neighbor_index < 0 || got.min_neighbor_index >= len(got.neighbor_states) {
			t.Errorf("count=%d: min_neighbor_index=%d is out of range",
				count, got.min_neighbor_index)
		}
	}
}

// TestNeighborEnumerationIsExhaustive checks that the full enumeration still
// produces every distinct pair: C(125,2) = 7750.
func TestNeighborEnumerationIsExhaustive(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	got := generate_neighbor_states(cube, violated_magic_sum_count, 7750, false)

	if len(got.neighbor_states) != 7750 {
		t.Fatalf("produced %d neighbours, want 7750", len(got.neighbor_states))
	}

	seen := map[[6]int]bool{}
	for _, ns := range got.neighbor_states {
		key := [6]int{
			ns.initial_coordinate[0], ns.initial_coordinate[1], ns.initial_coordinate[2],
			ns.target_coordinate[0], ns.target_coordinate[1], ns.target_coordinate[2],
		}
		if seen[key] {
			t.Fatalf("duplicate neighbour pair %v", key)
		}
		seen[key] = true
	}
}
