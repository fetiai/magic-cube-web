package solver

import (
	"time"
)

// ======== Hill Climbing Algorithms ========
type SwapPair struct {
	initial_coordinate []int
	target_coordinate  []int
}

type LocalSearchResultSteepestAscent struct {
	objective_function_logs []int
	swap_logs               []SwapPair
	initial_state           Cube
	final_state             Cube
	time                    int
	iteration               int
}

// Steepest Ascent Hill-climbing
func steepest_ascent_hill_climbing(rng *RNG, control *runControl, cube Cube, objective_function ObjectiveFunction) LocalSearchResultSteepestAscent {
	timeStart := time.Now()
	current_state := copy_cube(cube)
	iteration := 0 // iteration counter
	var local_search_result LocalSearchResultSteepestAscent
	objective_function_logs := []int{}
	var swap_pair SwapPair
	swap_logs := []SwapPair{}

	current_objective_function := objective_function(current_state)
	objective_function_logs = append(objective_function_logs, current_objective_function)
	// fmt.Println("Objective Function Value:", current_objective_function)

	improved := true
	for improved && current_objective_function > 0 {
		if control.tick(current_objective_function) {
			break
		}
		neighbor_states := generate_neighbor_states(rng, current_state, objective_function, 7750, false)
		best_neighbor_value := neighbor_states.min_objective_value
		best_neighbor_index := neighbor_states.min_neighbor_index
		if best_neighbor_value >= current_objective_function {
			improved = false
		} else {
			current_state = neighbor_states.neighbor_states[best_neighbor_index].swapped_cube_state
			current_objective_function = best_neighbor_value
			objective_function_logs = append(objective_function_logs, current_objective_function)

			swap_pair.initial_coordinate = neighbor_states.neighbor_states[best_neighbor_index].initial_coordinate
			swap_pair.target_coordinate = neighbor_states.neighbor_states[best_neighbor_index].target_coordinate
			swap_logs = append(swap_logs, swap_pair)

			// fmt.Println("Objective Function Value:", current_objective_function)
		}
		if improved {
			iteration += 1
		}
	}

	local_search_result.objective_function_logs = objective_function_logs
	local_search_result.swap_logs = swap_logs
	local_search_result.initial_state = copy_cube(cube)
	local_search_result.final_state = current_state
	local_search_result.iteration = iteration

	timeElapsed := time.Since(timeStart)
	local_search_result.time = int(timeElapsed.Milliseconds())
	return local_search_result
}

type LocalSearchResultSidewaysMove struct {
	objective_function_logs []int
	swap_logs               []SwapPair
	initial_state           Cube
	final_state             Cube
	max_sideways            int
	time                    int
	iteration               int
}

// Hill-climbing with Sideways Move
func hill_climbing_with_sideways_move(rng *RNG, control *runControl, cube Cube, objective_function ObjectiveFunction, max_sideways_allowed int) LocalSearchResultSidewaysMove {
	timeStart := time.Now()
	max_sideways := max_sideways_allowed
	current_state := copy_cube(cube)
	var local_search_result LocalSearchResultSidewaysMove
	objective_function_logs := []int{}
	var swap_pair SwapPair
	swap_logs := []SwapPair{}
	iteration := 0
	max_sideways_counter := 0

	current_objective_function := objective_function(current_state)
	objective_function_logs = append(objective_function_logs, current_objective_function)
	// fmt.Println("Initial Objective Function Value:", current_objective_function)
	improved := true

	for improved && current_objective_function > 0 {
		if control.tick(current_objective_function) {
			break
		}
		neighbor_states := generate_neighbor_states(rng, current_state, objective_function, 7750, false)
		best_neighbor_value := neighbor_states.min_objective_value
		best_neighbor_index := neighbor_states.min_neighbor_index
		if best_neighbor_value > current_objective_function { // neighbor lebih buruk
			improved = false
		} else {
			if max_sideways_counter < max_sideways {
				current_state = neighbor_states.neighbor_states[best_neighbor_index].swapped_cube_state
				if current_objective_function == best_neighbor_value {
					max_sideways_counter += 1 // sideways move
					// fmt.Printf("sideways move! %d\n", max_sideways_counter)
				} else {
					max_sideways_counter = 0
					// fmt.Println("sideways reset!")
				}
				current_objective_function = best_neighbor_value

				objective_function_logs = append(objective_function_logs, current_objective_function)

				swap_pair.initial_coordinate = neighbor_states.neighbor_states[best_neighbor_index].initial_coordinate
				swap_pair.target_coordinate = neighbor_states.neighbor_states[best_neighbor_index].target_coordinate
				swap_logs = append(swap_logs, swap_pair)

				// fmt.Println("Objective Function Value:", current_objective_function)
			} else {
				improved = false
			}
		}
		if improved {
			iteration += 1
		} // increment iteration
	}

	local_search_result.objective_function_logs = objective_function_logs
	local_search_result.swap_logs = swap_logs
	local_search_result.initial_state = copy_cube(cube)
	local_search_result.final_state = current_state
	local_search_result.max_sideways = max_sideways
	local_search_result.iteration = iteration

	timeElapsed := time.Since(timeStart)
	local_search_result.time = int(timeElapsed.Milliseconds())
	return local_search_result
}

// ======== Random Restart Hill-climbing ========
type LocalSearchResultRestart struct {
	objective_function_logs []int
	swap_logs               []SwapPair
	initial_state           Cube
	final_state             Cube
	max_restart             int
	time                    int
	iteration_per_restart   []int
	total_iteration         int

	// A restart replaces the whole cube with a fresh random permutation. That
	// is a discontinuity, not a swap of two cells, so it appends an objective
	// value without appending a swap. Consumers replaying swap_logs as an
	// animation therefore cannot derive the state at those points from the
	// swaps alone.
	//
	// restart_boundaries[i] is the index into objective_function_logs at which
	// the i-th restart's new value was recorded; restart_states[i] is the flat
	// 125-number cube the search jumped to. Together they let a consumer
	// reconstruct every intermediate state exactly.
	restart_boundaries []int
	restart_states     [][]int
	restart_iteration  int
}

func random_restart_hill_climbing(rng *RNG, control *runControl, cube Cube, objective_function ObjectiveFunction, max_restart_allowed_input int) LocalSearchResultRestart {
	timeStart := time.Now()
	current_state := copy_cube(cube)
	max_restart_allowed := max_restart_allowed_input
	restart_iteration := 0
	iteration_per_every_restart := []int{}
	var local_search_result LocalSearchResultRestart
	objective_function_logs := []int{}
	var swap_pair SwapPair
	swap_logs := []SwapPair{}
	restart_boundaries := []int{}
	restart_states := [][]int{}
	current_objective_function := objective_function(current_state)
	objective_function_logs = append(objective_function_logs, current_objective_function)
	// fmt.Println("Initial Objective Function Value:", current_objective_function)

	iteration_per_restart_counter := 0
	for current_objective_function > 0 && restart_iteration < max_restart_allowed+1 {
		if control.tick(current_objective_function) {
			break
		}
		neighbor_states := generate_neighbor_states(rng, current_state, objective_function, 7750, false)
		best_neighbor_value := neighbor_states.min_objective_value
		best_neighbor_index := neighbor_states.min_neighbor_index

		if best_neighbor_value >= current_objective_function && restart_iteration == max_restart_allowed {
			iteration_per_every_restart = append(iteration_per_every_restart, iteration_per_restart_counter)
			break
		}
		if best_neighbor_value >= current_objective_function && restart_iteration < max_restart_allowed {
			iteration_per_every_restart = append(iteration_per_every_restart, iteration_per_restart_counter)
			iteration_per_restart_counter = 0
			restart_iteration += 1
			current_state = randomize_cube(rng, current_state)
			// fmt.Println("restarting...")
			current_objective_function = objective_function(current_state)

			// Record where the trajectory jumps, and to what. The objective
			// value for this state is appended at the bottom of the loop, so
			// its index is the current length of the log.
			restart_boundaries = append(restart_boundaries, len(objective_function_logs))
			restart_states = append(restart_states, generate_numbers_from_cube(current_state))
		} else {
			current_state = neighbor_states.neighbor_states[best_neighbor_index].swapped_cube_state
			current_objective_function = best_neighbor_value

			swap_pair.initial_coordinate = neighbor_states.neighbor_states[best_neighbor_index].initial_coordinate
			swap_pair.target_coordinate = neighbor_states.neighbor_states[best_neighbor_index].target_coordinate
			swap_logs = append(swap_logs, swap_pair)
			iteration_per_restart_counter += 1

		}
		objective_function_logs = append(objective_function_logs, current_objective_function)
		// fmt.Println("Objective Function Value:", current_objective_function)
	}

	total_iteration := 0 // count total iteration
	for i := range iteration_per_every_restart {
		total_iteration += iteration_per_every_restart[i]
	}

	local_search_result.objective_function_logs = objective_function_logs
	local_search_result.swap_logs = swap_logs
	local_search_result.initial_state = copy_cube(cube)
	local_search_result.final_state = current_state
	local_search_result.max_restart = max_restart_allowed
	local_search_result.iteration_per_restart = iteration_per_every_restart
	local_search_result.restart_iteration = restart_iteration
	local_search_result.total_iteration = total_iteration
	local_search_result.restart_boundaries = restart_boundaries
	local_search_result.restart_states = restart_states
	timeElapsed := time.Since(timeStart)
	local_search_result.time = int(timeElapsed.Milliseconds())
	return local_search_result
}

// ======== Stochastic Hill-climbing ========

type LocalSearchResultStochastic struct {
	objective_function_logs []int
	swap_logs               []SwapPair
	initial_state           Cube
	final_state             Cube
	time                    int
	iteration               int
	max_iteration           int
}

func stochastic_hill_climbing(rng *RNG, control *runControl, cube Cube, objective_function ObjectiveFunction, max_iteration_allowed int) LocalSearchResultStochastic {
	timeStart := time.Now()
	max_iteration := max_iteration_allowed
	current_state := copy_cube(cube)
	current_iteration := 0
	var local_search_result LocalSearchResultStochastic
	objective_function_logs := []int{}
	var swap_pair SwapPair
	swap_logs := []SwapPair{}

	current_objective_function := objective_function(current_state)
	objective_function_logs = append(objective_function_logs, current_objective_function)
	// fmt.Printf("Objective Function Value: %d, Current Iteration: %d\n", current_objective_function, current_iteration)

	for current_iteration < max_iteration && current_objective_function > 0 {
		if control.tick(current_objective_function) {
			break
		}
		neighbor_states := generate_neighbor_states(rng, current_state, objective_function, 1, true)
		random_neighbor_index := neighbor_states.min_neighbor_index
		random_neighbor := neighbor_states.neighbor_states[random_neighbor_index]
		random_neighbor_value := random_neighbor.objective_function_value

		if random_neighbor_value < current_objective_function {
			current_state = random_neighbor.swapped_cube_state
			current_objective_function = random_neighbor_value
			objective_function_logs = append(objective_function_logs, current_objective_function)

			swap_pair.initial_coordinate = random_neighbor.initial_coordinate
			swap_pair.target_coordinate = random_neighbor.target_coordinate
			swap_logs = append(swap_logs, swap_pair)
		}
		// fmt.Printf("Objective Function Value: %d, Current Iteration: %d\n", current_objective_function, current_iteration + 1)

		current_iteration += 1
	}

	local_search_result.objective_function_logs = objective_function_logs
	local_search_result.swap_logs = swap_logs
	local_search_result.initial_state = copy_cube(cube)
	local_search_result.final_state = current_state
	local_search_result.max_iteration = max_iteration
	local_search_result.iteration = current_iteration
	timeElapsed := time.Since(timeStart)
	local_search_result.time = int(timeElapsed.Milliseconds())
	return local_search_result
}
