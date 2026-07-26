package solver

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
	
	min_objective_value := 32767 // max int16
	min_neighbor_index := -1
	neighbor_states := []NeighborState{}
	
	index := 0
	var neighbor_state NeighborState

	if !random_range { // Undefined random range -> 7750 successors
		innerLoop:
		for i := range n * n * n {
			outerLoop:
			for j := i + 1; j < n * n * n; j++ {
				if index >= count { break }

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
					break outerLoop
					break innerLoop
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

