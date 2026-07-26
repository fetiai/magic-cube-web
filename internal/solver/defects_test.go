package solver

import "testing"

// TestCrossoverDoesNotCorruptParents guards the aliasing bug. Building the
// children with append on a re-slice of the parent wrote into the parent's
// own backing array, so the second child was built from already-corrupted
// data and both children aliased their parents' memory.
func TestCrossoverDoesNotCorruptParents(t *testing.T) {
	for range 200 {
		parent1 := generate_random_cube(testRNG())
		parent2 := generate_random_cube(testRNG())

		before1 := generate_numbers_from_cube(parent1)
		before2 := generate_numbers_from_cube(parent2)

		crossoverTwoSlices(testRNG(), parent1, parent2)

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
	parent1 := generate_random_cube(testRNG())
	parent2 := generate_random_cube(testRNG())

	child1, child2 := crossoverTwoSlices(testRNG(), parent1, parent2)

	snapshot := generate_numbers_from_cube(child2)
	child1[0][0][0] = -999

	if generate_numbers_from_cube(child2)[0] != snapshot[0] {
		t.Error("mutating child1 changed child2: children share backing memory")
	}
}

// TestOrderCrossoverPreservesPermutation is the core property of OX: given
// two arrangements of 1..125, every child must be another arrangement.
func TestOrderCrossoverPreservesPermutation(t *testing.T) {
	for range 500 {
		parent1 := generate_random_cube(testRNG())
		parent2 := generate_random_cube(testRNG())

		child1, child2 := crossoverTwoSlices(testRNG(), parent1, parent2)

		if !isPermutation(generate_numbers_from_cube(child1)) {
			t.Fatal("child1 is not a permutation of 1..125")
		}
		if !isPermutation(generate_numbers_from_cube(child2)) {
			t.Fatal("child2 is not a permutation of 1..125")
		}
	}
}

// TestOrderCrossoverSegment checks OX's defining behaviour on a small,
// hand-checkable case: the segment comes from the first parent verbatim and
// the rest follows the second parent's order, wrapping after the segment.
func TestOrderCrossoverSegment(t *testing.T) {
	parent1 := []int{1, 2, 3, 4, 5, 6, 7}
	parent2 := []int{7, 6, 5, 4, 3, 2, 1}

	// Segment [2,5) takes 3,4,5 from parent1, so child[2:5] = 3,4,5.
	// Filling then starts at index 5 and walks parent2 from index 5 onward,
	// wrapping, skipping values the segment already holds:
	//   parent2[5]=2 -> child[5]    parent2[6]=1 -> child[6]
	//   parent2[0]=7 -> child[0]    parent2[1]=6 -> child[1]
	//   parent2[2..4]=5,4,3 are already taken and are skipped.
	got := order_crossover(parent1, parent2, 2, 5)
	want := []int{7, 6, 3, 4, 5, 2, 1}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order_crossover = %v, want %v", got, want)
		}
	}
}

// TestGeneticProducesValidCubes verifies that the whole genetic algorithm,
// crossover and mutation together, yields a cube that is still an
// arrangement of 1..125. Mutation swaps two cells, which is permutation-
// preserving, and OX guarantees the crossover half.
func TestGeneticProducesValidCubes(t *testing.T) {
	for _, objective := range []ObjectiveFunction{
		violated_magic_sum_count, sum_of_magic_sum_differences,
	} {
		result := genetic_algorithm(testRNG(), nil, objective, 10, 5)

		if len(result.final_best_cube) == 0 {
			t.Fatal("final_best_cube is empty; the best-value sentinel never matched")
		}
		if !isPermutation(generate_numbers_from_cube(result.final_best_cube)) {
			t.Error("final_best_cube is not a permutation of 1..125")
		}
		if !isPermutation(generate_numbers_from_cube(result.initial_best_cube)) {
			t.Error("initial_best_cube is not a permutation of 1..125")
		}
		for i, cube := range result.final_cube {
			if !isPermutation(generate_numbers_from_cube(cube)) {
				t.Errorf("final_cube[%d] is not a permutation of 1..125", i)
			}
		}
	}
}

// TestSelectionPressure guards the reset of final_cube before selection.
// Without it the selected parents were appended past the range crossover
// reads, so from the second generation onward selection was ignored. With
// selection working, the best objective value across generations must not
// drift worse than the starting population's best by a wide margin.
func TestSelectionPressure(t *testing.T) {
	result := genetic_algorithm(testRNG(), nil, violated_magic_sum_count, 20, 8)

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
		steepest_ascent_hill_climbing(testRNG(), nil, cube, sum_of_magic_sum_differences)
	})
	t.Run("sideways_move", func(t *testing.T) {
		hill_climbing_with_sideways_move(testRNG(), nil, cube, sum_of_magic_sum_differences, 5)
	})
	t.Run("random_restart", func(t *testing.T) {
		random_restart_hill_climbing(testRNG(), nil, cube, sum_of_magic_sum_differences, 1)
	})
	t.Run("stochastic", func(t *testing.T) {
		stochastic_hill_climbing(testRNG(), nil, cube, sum_of_magic_sum_differences, 100)
	})
	t.Run("simulated_annealing", func(t *testing.T) {
		simulated_annealing(testRNG(), nil, cube, sum_of_magic_sum_differences, 100, 0.99)
	})
	t.Run("genetic", func(t *testing.T) {
		result := genetic_algorithm(testRNG(), nil, sum_of_magic_sum_differences, 10, 3)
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
		got := generate_neighbor_states(testRNG(), cube, violated_magic_sum_count, count, false)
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
	got := generate_neighbor_states(testRNG(), cube, violated_magic_sum_count, 7750, false)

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
