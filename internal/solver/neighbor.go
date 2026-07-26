package solver

import "math"

type NeighborState struct {
    objective_function_value int
    initial_coordinate []int
	target_coordinate []int
	swapped_cube_state Cube
}
type AllNeighbors struct {
	min_objective_value int
	min_neighbor_index int
	neighbor_states []NeighborState
}
func generate_neighbor_states(cube Cube, objective_function ObjectiveFunction, count int, random_range bool) AllNeighbors {
	var all_neighbors AllNeighbors
	
	// Sentinel must exceed any reachable objective value. It was previously
	// 32767, which holds for violated_magic_sum_count (max 109) but not for
	// sum_of_magic_sum_differences, whose value can be far larger. When every
	// neighbour scored above the sentinel, min_neighbor_index stayed -1 and
	// callers that index directly into neighbor_states panicked.
	min_objective_value := math.MaxInt
	min_neighbor_index := -1
	neighbor_states := []NeighborState{}
	
	index := 0
	var neighbor_state NeighborState

	if !random_range { // Undefined random range -> 7750 successors
		// The labels here were previously inverted: the outer loop was
		// labelled innerLoop and vice versa, so "break outerLoop" left only
		// the inner loop and the intended full exit relied on a second,
		// unreachable break. Harmless at count = 7750 (exactly C(125,2), so
		// the cap is never reached), but wrong for any smaller count.
		enumerate:
		for i := range n * n * n {
			for j := i + 1; j < n * n * n; j++ {
				if index >= count { break enumerate }

				swapped_cube_state := copy_cube(cube)

				initial_coordinate := []int{fd(fd(i, n), n), fd(i, n) % n, i % n}
				target_coordinate := []int{fd(fd(j, n), n), fd(j, n) % n, j % n}
				swapped_cube_state[initial_coordinate[0]][initial_coordinate[1]][initial_coordinate[2]], swapped_cube_state[target_coordinate[0]][target_coordinate[1]][target_coordinate[2]] = swapped_cube_state[target_coordinate[0]][target_coordinate[1]][target_coordinate[2]], swapped_cube_state[initial_coordinate[0]][initial_coordinate[1]][initial_coordinate[2]]

				neighbor_state.initial_coordinate = initial_coordinate
				neighbor_state.target_coordinate = target_coordinate
				neighbor_state.swapped_cube_state = swapped_cube_state
				neighbor_state.objective_function_value = objective_function(swapped_cube_state)

				if neighbor_state.objective_function_value < min_objective_value {
					min_objective_value = neighbor_state.objective_function_value
					min_neighbor_index = index
				}
				neighbor_states = append(neighbor_states, neighbor_state)

				index += 1
				if index >= count {
					break enumerate
				}
			}
		}
	} else { // Defined random range -> n successors
		for index < count {
			swapped_cube_state := copy_cube(cube)

			i := randRange(0, 124)
			j := randRange(i+1, 125)
			
			initial_coordinate := []int{fd(fd(i, n), n), fd(i, n) % n, i % n}
			target_coordinate := []int{fd(fd(j, n), n), fd(j, n) % n, j % n}
			swapped_cube_state[initial_coordinate[0]][initial_coordinate[1]][initial_coordinate[2]], swapped_cube_state[target_coordinate[0]][target_coordinate[1]][target_coordinate[2]] = swapped_cube_state[target_coordinate[0]][target_coordinate[1]][target_coordinate[2]], swapped_cube_state[initial_coordinate[0]][initial_coordinate[1]][initial_coordinate[2]]

			neighbor_state.initial_coordinate = initial_coordinate
			neighbor_state.target_coordinate = target_coordinate
			neighbor_state.swapped_cube_state = swapped_cube_state
			neighbor_state.objective_function_value = objective_function(swapped_cube_state)

			if neighbor_state.objective_function_value < min_objective_value {
				min_objective_value = neighbor_state.objective_function_value
				min_neighbor_index = index
			}
			neighbor_states = append(neighbor_states, neighbor_state)
			
			index += 1
		}
	}

	all_neighbors.min_objective_value = min_objective_value
	all_neighbors.min_neighbor_index = min_neighbor_index
	all_neighbors.neighbor_states = neighbor_states
	return all_neighbors
}

