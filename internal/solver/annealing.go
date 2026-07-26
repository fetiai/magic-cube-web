package solver

import (
	"math"
	"time"
)

// ======== Simulated Annealing ========
type SimulatedAnnealingResult struct {
	objective_function_logs []int
	swap_logs               []SwapPair
	initial_state           Cube
	final_state             Cube
	stuck_iteration         int // frekuensi stuck
	time                    int
	not_changed             int       // delta_E <= 0 tetapi tidak berubah
	probability_plot        []float64 // plot e^delteE/T for visualization purpose
}

func schedule_temperature(current_iteration float64, current_temperature float64, cooling_rate float64) float64 {

	tempValue := current_temperature * math.Pow(cooling_rate, current_iteration)
	if tempValue < 0.00005 {
		return 0.0
	}
	return tempValue
}

func simulated_annealing(rng *RNG, control *runControl, cube Cube, objective_function ObjectiveFunction, initial_temperature float64, cooling_rate float64) SimulatedAnnealingResult {
	timeStart := time.Now()         // for time elapsed purpose
	probability_plot := []float64{} // for visualization purpose
	current_state := copy_cube(cube)
	stuck_iteration := 0
	var simulated_local_result SimulatedAnnealingResult
	objective_function_logs := []int{}
	var swap_pair SwapPair
	swap_logs := []SwapPair{}
	var current_iteration float64 = 1
	current_temperature := initial_temperature
	current_objective_function := objective_function(current_state)
	objective_function_logs = append(objective_function_logs, current_objective_function)
	// fmt.Printf("Objective Function Value: %d, Current Iteration: %d, Current Temperature: %f\n", current_objective_function, int(current_iteration), current_temperature)

	tidakBerubah := 0 // cek deltaE < 0 tetapi tidak berpindah
	// for current_iteration < max_iteration && current_objective_function > 0 {
	for current_temperature > 0.0 && current_objective_function > 0 {
		if control.tick(current_objective_function) {
			break
		}
		current_temperature = schedule_temperature(current_iteration, current_temperature, cooling_rate)
		// fmt.Printf("Current Temperature: %f\n", current_temperature)
		// fmt.Println(temperature)
		if current_temperature == 0.0 {
			break
		}
		neighbor_states := generate_neighbor_states(rng, current_state, objective_function, 1, true)
		random_neighbor_index := neighbor_states.min_neighbor_index
		random_neighbor := neighbor_states.neighbor_states[random_neighbor_index]
		random_neighbor_value := random_neighbor.objective_function_value

		delta_E := float64(current_objective_function - random_neighbor_value)
		if delta_E > 0 {
			probability_plot = append(probability_plot, 1)
			current_state = random_neighbor.swapped_cube_state
			current_objective_function = random_neighbor_value
			objective_function_logs = append(objective_function_logs, current_objective_function)

			swap_pair.initial_coordinate = random_neighbor.initial_coordinate
			swap_pair.target_coordinate = random_neighbor.target_coordinate
			swap_logs = append(swap_logs, swap_pair)
		} else {
			probability := math.Exp(delta_E / current_temperature)
			probability_plot = append(probability_plot, probability)
			if probability > rng.Float64() {
				current_state = random_neighbor.swapped_cube_state
				current_objective_function = random_neighbor_value
				objective_function_logs = append(objective_function_logs, current_objective_function)

				swap_pair.initial_coordinate = random_neighbor.initial_coordinate
				swap_pair.target_coordinate = random_neighbor.target_coordinate
				swap_logs = append(swap_logs, swap_pair)
				stuck_iteration += 1
			} else {
				tidakBerubah += 1
			} // karena lebih buruk dan tidak masuk threshold
		}
		// fmt.Printf("Objective Function Value: %d, Current Iteration: %d, Current Temperature: %f\n", current_objective_function, int(current_iteration), current_temperature)
		current_iteration += 1
	}

	simulated_local_result.objective_function_logs = objective_function_logs
	simulated_local_result.swap_logs = swap_logs
	simulated_local_result.initial_state = copy_cube(cube)
	simulated_local_result.final_state = current_state
	simulated_local_result.stuck_iteration = stuck_iteration
	simulated_local_result.not_changed = tidakBerubah
	simulated_local_result.probability_plot = probability_plot
	timeElapsed := time.Since(timeStart)
	simulated_local_result.time = int(timeElapsed.Milliseconds())
	return simulated_local_result
}
