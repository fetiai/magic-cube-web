package solver

import (
	"math"
	"time"
)

// ======== Genetic Algorithm ========

// copy_population deep-copies a slice of cubes. slices.Clone is shallow: it
// copies the outer slice header only, so every cube would keep sharing its
// backing arrays. Mutation swaps cells in place, so those edits leaked
// across the initial, current and final populations and the reported
// initial state did not reflect the true starting population.
func copy_population(cubes []Cube) []Cube {
	copied := make([]Cube, len(cubes))
	for i := range cubes {
		copied[i] = copy_cube(cubes[i])
	}
	return copied
}

// order_crossover applies order crossover (OX) to two permutations.
//
// A cube is an arrangement of the values 1..125, so crossover has to yield
// another arrangement. Splicing two permutations at a single point does not:
// each half can repeat values the other half already holds, producing a
// child with duplicates and gaps that is not a cube state at all.
//
// OX preserves the permutation. The segment [start, end) is copied from the
// first parent, then the remaining positions are filled with the values the
// second parent supplies, read in its own order starting just after the
// segment and wrapping, skipping any value the segment already contains.
// Relative order from the second parent is preserved for everything outside
// the segment.
func order_crossover(parent1_num, parent2_num []int, start, end int) []int {
	size := len(parent1_num)
	child := make([]int, size)

	// Values are 1..125, so a zero entry marks a position not yet filled.
	taken := make([]bool, size+1)
	for i := start; i < end; i++ {
		child[i] = parent1_num[i]
		taken[parent1_num[i]] = true
	}

	pos := end % size
	for k := range size {
		value := parent2_num[(end+k)%size]
		if taken[value] {
			continue
		}
		child[pos] = value
		taken[value] = true
		pos = (pos + 1) % size
	}

	return child
}

func crossoverTwoSlices(rng *RNG, parent1, parent2 Cube) (Cube, Cube) {
	parent1_num := generate_numbers_from_cube(parent1)
	parent2_num := generate_numbers_from_cube(parent2)

	// Two distinct cut points define the copied segment. Drawing start from
	// 0..size-2 and end from start+1..size-1 keeps the segment non-empty and
	// proper, so neither child is a straight copy of a parent.
	size := len(parent1_num)
	start := rng.IntN(size - 1)
	end := start + 1 + rng.IntN(size-start-1)

	child1_num := order_crossover(parent1_num, parent2_num, start, end)
	child2_num := order_crossover(parent2_num, parent1_num, start, end)

	// generate child cubes
	child1 := generate_cube_from_numbers(child1_num)
	child2 := generate_cube_from_numbers(child2_num)

	return child1, child2
}

func swapCubeOfCubes(cube Cube, x1 int, x2 int, y1 int, y2 int, z1 int, z2 int) {
	cube[x1][y1][z1], cube[x2][y2][z2] = cube[x2][y2][z2], cube[x1][y1][z1]
}

type GeneticAlgorithmResult struct {

	// initial state
	initial_cube       []Cube
	initial_best_cube  Cube // for visualization: initial state of cube (best cube)
	initial_best_value int  // initial value of the best cube (best value)

	// final state
	final_cube       []Cube //
	final_best_cube  Cube   // for visualization: final state of cube (best cube)
	final_best_value int    // final value of the best cube (best value)

	// iteration visualization purpose
	objective_value_plot []int // for visualization: plot of the best value of every iteration
	avg_objective_value  []int // for visualization: average of the best valie (accumulative of all iterations)
	// essential constants
	population int
	iteration  int
	time       int
}

func genetic_algorithm(rng *RNG, control *runControl, objective_function ObjectiveFunction, n_population int, n_iteration int) GeneticAlgorithmResult {

	// Essential constants
	var genetic_algorithm_result GeneticAlgorithmResult
	timeStart := time.Now()
	population := n_population
	iteration := n_iteration

	// The best-value sentinels below must exceed any reachable objective
	// value. They were previously 999, which happens to work for
	// violated_magic_sum_count (max 109) but not for
	// sum_of_magic_sum_differences. When every candidate scored above the
	// sentinel, the best cube was never assigned and stayed an empty Cube{},
	// panicking on the next index.

	// initial state (constant) -> consists of n_population cubes
	initial_cube := []Cube{}
	initial_best_cube := Cube{}
	initial_best_value := math.MaxInt

	// final state (always treat the last) -> consists of n_population cubes
	final_cube := []Cube{}
	final_best_cube := Cube{}
	final_best_value := math.MaxInt

	objective_value_plot := []int{} // for visualization: plot of the best value of every iteration
	avg_objective_value := []int{}  // for visualization: average of the value of every iteration
	obj_value_sum := 0

	// Used for iterations
	current_cube := []Cube{}
	_ = current_cube

	// ===== generate n random cubes to initial_cube, copy to current_cube =====

	// get initial_best_cube, initial_best_value
	// generate random n_population initial cubes
	// NOT yet iteration

	for i := range population {
		_ = i
		initial_cube = append(initial_cube, generate_random_cube(rng)) // generate n random cubes
		obj_value_check := objective_function(initial_cube[i])         // check objective value
		obj_value_sum += obj_value_check
		if obj_value_check < initial_best_value { //get the best initial value
			initial_best_value = obj_value_check
			initial_best_cube = initial_cube[i]
		}
	}

	// count initial avg_objective_value
	avg_objective_value = append(avg_objective_value, obj_value_sum/population)

	// deep copy initial_cube into current_cube
	current_cube = copy_population(initial_cube)

	// ===== initial max objective value plot ======
	objective_value_plot = append(objective_value_plot, initial_best_value)

	// The best value seen so far, reported as progress while the run is in
	// flight. It starts at the initial population's best.
	current_best_objective := initial_best_value

	// ===== Start of Iterations ======
	for i := range iteration {
		if control.tick(current_best_objective) {
			break
		}
		_ = i
		obj_value_sum = 0
		// initial preparation for iterations
		current_best_value := math.MaxInt
		fitness_sum := 0.0
		// best_objective_value = 999
		n_objective_value := []int{}

		// ===== Count all fitness value =====
		fitness_value := []float64{}
		for j := range population { // check fitness value
			_ = j
			n_objective_value = append(n_objective_value, objective_function(current_cube[j]))
			fitness_value = append(fitness_value, 1.0/float64(n_objective_value[j]+1))
		}

		// Normalize fitness values
		for _, value := range fitness_value {
			fitness_sum += value
		}
		for j := range fitness_value {
			fitness_value[j] /= fitness_sum
		}

		// ===== Selection using weightedRandomChoiceFloat =====
		// final_cube must be emptied before selection appends to it. It still
		// holds the previous generation, carried over at the end of the last
		// iteration, and crossover below reads indices 0..population-1. Without
		// this reset the selected parents land at population..2*population-1
		// and are never read, so from the second generation onward selection
		// had no effect and the search ran with no selection pressure at all.
		final_cube = []Cube{}
		for j := range population { // spin wheel (weighted probs)
			_ = j
			x := rng.weightedChoice(fitness_value)
			// fmt.Printf("x: %d\n", x)
			final_cube = append(final_cube, current_cube[x]) // from chosen x index using weighted func
		}

		current_cube = []Cube{}

		// ===== Crossover =====
		if isEven(population) {
			for j := 0; j < population; j += 2 {
				_ = j
				child1, child2 := crossoverTwoSlices(rng, final_cube[j], final_cube[j+1])
				current_cube = append(current_cube, child1)
				current_cube = append(current_cube, child2)
			}
		} else {
			for j := 0; j < population-1; j += 2 {
				_ = j
				child1, child2 := crossoverTwoSlices(rng, final_cube[j], final_cube[j+1])
				current_cube = append(current_cube, child1)
				current_cube = append(current_cube, child2)
			}
			current_cube = append(current_cube, final_cube[population-1])

			child1, child2 := crossoverTwoSlices(rng, final_cube[population-1], final_cube[0])
			_ = child2
			current_cube = append(current_cube, child1)
		}

		// ===== Mutation =====
		// mutation used: swap between 2 cube of 5*5*5 cubes
		for j := range population {
			_ = j
			x1 := rng.IntN(5)
			y1 := rng.IntN(5)
			z1 := rng.IntN(5)

			x2 := rng.IntN(5)
			y2 := rng.IntN(5)
			z2 := rng.IntN(5)
			swapCubeOfCubes(current_cube[j], x1, x2, y1, y2, z1, z2)
		}

		// Find the best value of final state before moving to the next iteration
		for j := range population {
			_ = j
			obj_value_check := objective_function(current_cube[j])
			obj_value_sum += obj_value_check
			if obj_value_check < current_best_value {
				current_best_value = obj_value_check
			}
		}

		avg_objective_value = append(avg_objective_value, obj_value_sum/population)

		objective_value_plot = append(objective_value_plot, current_best_value)
		current_best_objective = current_best_value

		// Preparation to next iteration
		// Copy final into current
		// Free up final state
		final_cube = copy_population(current_cube)
	}

	// Put final best cube after all iterations finished
	for i := range population {
		_ = i

		obj_value_check := objective_function(final_cube[i])
		if obj_value_check < final_best_value {
			final_best_value = obj_value_check
			final_best_cube = final_cube[i]
		}
	}

	genetic_algorithm_result.initial_cube = initial_cube
	genetic_algorithm_result.initial_best_cube = initial_best_cube
	genetic_algorithm_result.initial_best_value = initial_best_value
	genetic_algorithm_result.final_cube = final_cube
	genetic_algorithm_result.final_best_cube = final_best_cube
	genetic_algorithm_result.final_best_value = final_best_value
	genetic_algorithm_result.objective_value_plot = objective_value_plot
	genetic_algorithm_result.avg_objective_value = avg_objective_value
	genetic_algorithm_result.population = population
	genetic_algorithm_result.iteration = iteration
	timeElapsed := time.Since(timeStart)
	genetic_algorithm_result.time = int(timeElapsed.Milliseconds())
	return genetic_algorithm_result
}
