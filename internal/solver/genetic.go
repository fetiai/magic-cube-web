package solver

import (
	"math/rand/v2"
	"slices"
	"time"
)

// ======== Genetic Algorithm ========
func crossoverTwoSlices(parent1, parent2 Cube) (Cube, Cube) {
	parent1_num := generate_numbers_from_cube(parent1)
	parent2_num := generate_numbers_from_cube(parent2)

	// crossover
	crossover_point := rand.IntN(125)
	child1_num := append(parent1_num[:crossover_point], parent2_num[crossover_point:]...)
	child2_num := append(parent2_num[:crossover_point], parent1_num[crossover_point:]...)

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
	initial_cube []Cube
	initial_best_cube Cube // for visualization: initial state of cube (best cube)
	initial_best_value int // initial value of the best cube (best value) 

	// final state
	final_cube []Cube // 
	final_best_cube Cube // for visualization: final state of cube (best cube)
	final_best_value int // final value of the best cube (best value)

	// iteration visualization purpose
	objective_value_plot []int // for visualization: plot of the best value of every iteration
	avg_objective_value []int // for visualization: average of the best valie (accumulative of all iterations)
	// essential constants
	population int
	iteration int
	time int
}

func genetic_algorithm(objective_function ObjectiveFunction, n_population int, n_iteration int) GeneticAlgorithmResult {
	
	// Essential constants
	var genetic_algorithm_result GeneticAlgorithmResult
	timeStart := time.Now()
	population := n_population
	iteration := n_iteration
	
	// initial state (constant) -> consists of n_population cubes
	initial_cube := []Cube{}
	initial_best_cube := Cube{}
	initial_best_value := 999

	// final state (always treat the last) -> consists of n_population cubes
	final_cube := []Cube{}
	final_best_cube := Cube{}
	final_best_value := 999

	objective_value_plot := []int{} // for visualization: plot of the best value of every iteration
	avg_objective_value := []int{} // for visualization: average of the value of every iteration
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
		initial_cube = append(initial_cube, generate_random_cube()) // generate n random cubes
		obj_value_check := objective_function(initial_cube[i]) // check objective value
		obj_value_sum += obj_value_check
		if obj_value_check < initial_best_value { //get the best initial value
			initial_best_value = obj_value_check
			initial_best_cube = initial_cube[i]
		}
	}

	// count initial avg_objective_value
	avg_objective_value = append(avg_objective_value, obj_value_sum / population)

	// deep copy initial_cube into current_cube
	current_cube = slices.Clone(initial_cube)

	// ===== initial max objective value plot ======
	objective_value_plot = append(objective_value_plot, initial_best_value)

	// ===== Start of Iterations ======
	for i := range iteration {
		_ = i
		obj_value_sum = 0
		// initial preparation for iterations
		current_best_value := 999
		fitness_sum := 0.0
		// best_objective_value = 999
		n_objective_value := []int{}

		// ===== Count all fitness value =====
		fitness_value := []float64{}
		for j := range population { // check fitness value
			_ = j
			n_objective_value = append(n_objective_value, objective_function(current_cube[j]))
			fitness_value = append(fitness_value, 1.0 / float64(n_objective_value[j] + 1))
		}

		// Normalize fitness values
		for _, value := range fitness_value {
			fitness_sum += value
		}
		for j := range fitness_value {
			fitness_value[j] /= fitness_sum
		}

		final_cube = []Cube{}
		// ===== Selection using weightedRandomChoiceFloat =====
		for j := range population { // spin wheel (weighted probs)
			_ = j
			x := weightedRandomChoiceFloat(fitness_value)
			// fmt.Printf("x: %d\n", x)
			final_cube = append(final_cube, current_cube[x]) // from chosen x index using weighted func
		}

		current_cube = []Cube{}

		// ===== Crossover =====
		if isEven(population) {
			for j := 0; j < population; j += 2 {
				_ = j
				child1, child2 := crossoverTwoSlices(final_cube[j], final_cube[j+1])
				current_cube = append(current_cube, child1)
				current_cube = append(current_cube, child2)
			}
		} else {
			for j := 0; j < population-1; j += 2 {
				_ = j
				child1, child2 := crossoverTwoSlices(final_cube[j], final_cube[j+1])
				current_cube = append(current_cube, child1)
				current_cube = append(current_cube, child2)
			}
			current_cube = append(current_cube, final_cube[population-1])

			child1, child2 := crossoverTwoSlices(final_cube[population-1], final_cube[0])
			_ = child2
			current_cube = append(current_cube, child1)
		}

		// ===== Mutation =====
		// mutation used: swap between 2 cube of 5*5*5 cubes
		for j := range population {
			_ = j
			x1 := rand.IntN(5)
			y1 := rand.IntN(5)
			z1 := rand.IntN(5)

			x2 := rand.IntN(5)
			y2 := rand.IntN(5)
			z2 := rand.IntN(5)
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

		avg_objective_value = append(avg_objective_value, obj_value_sum / population)

		objective_value_plot = append(objective_value_plot, current_best_value)

		// Preparation to next iteration
		// Copy final into current
		// Free up final state
		final_cube = []Cube{}
		_ = final_cube
		final_cube = slices.Clone(current_cube)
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

