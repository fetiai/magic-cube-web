package solver

import "testing"

// TestRestartBoundariesAreConsistent checks the bookkeeping lines up: one
// boundary and one recorded state per restart performed.
func TestRestartBoundariesAreConsistent(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	result := random_restart_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 3)

	if got, want := len(result.restart_boundaries), result.restart_iteration; got != want {
		t.Errorf("restart_boundaries has %d entries, want %d (one per restart)", got, want)
	}
	if got, want := len(result.restart_states), result.restart_iteration; got != want {
		t.Errorf("restart_states has %d entries, want %d (one per restart)", got, want)
	}

	for i, state := range result.restart_states {
		if !isPermutation(state) {
			t.Errorf("restart_states[%d] is not a permutation of 1..125", i)
		}
	}

	// Boundaries must be strictly increasing and index into the log.
	previous := -1
	for i, boundary := range result.restart_boundaries {
		if boundary <= previous {
			t.Errorf("restart_boundaries[%d] = %d is not after the previous (%d)",
				i, boundary, previous)
		}
		if boundary >= len(result.objective_function_logs) {
			t.Errorf("restart_boundaries[%d] = %d is past the end of the log (%d)",
				i, boundary, len(result.objective_function_logs))
		}
		previous = boundary
	}
}

// TestRestartTrajectoryReplays is the property the front end depends on:
// replaying the swaps, jumping to the recorded state at each boundary, must
// reproduce every objective value in the log. This is what makes the search
// animatable despite restarts not being expressible as swaps.
func TestRestartTrajectoryReplays(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	result := random_restart_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 3)

	boundaries := map[int]int{} // log index -> restart index
	for i, b := range result.restart_boundaries {
		boundaries[b] = i
	}

	state := copy_cube(result.initial_state)
	if got, want := violated_magic_sum_count(state), result.objective_function_logs[0]; got != want {
		t.Fatalf("initial objective value = %d, want %d", got, want)
	}

	swapIndex := 0
	for logIndex := 1; logIndex < len(result.objective_function_logs); logIndex++ {
		if restartIndex, isRestart := boundaries[logIndex]; isRestart {
			// A restart: jump to the recorded state rather than applying a swap.
			state = generate_cube_from_numbers(result.restart_states[restartIndex])
		} else {
			if swapIndex >= len(result.swap_logs) {
				t.Fatalf("log index %d needs swap %d but only %d swaps exist",
					logIndex, swapIndex, len(result.swap_logs))
			}
			swap := result.swap_logs[swapIndex]
			a, b := swap.initial_coordinate, swap.target_coordinate
			state[a[0]][a[1]][a[2]], state[b[0]][b[1]][b[2]] =
				state[b[0]][b[1]][b[2]], state[a[0]][a[1]][a[2]]
			swapIndex++
		}

		if got, want := violated_magic_sum_count(state), result.objective_function_logs[logIndex]; got != want {
			t.Fatalf("replay diverges at log index %d: objective = %d, want %d",
				logIndex, got, want)
		}
	}

	if swapIndex != len(result.swap_logs) {
		t.Errorf("replay consumed %d swaps, but %d were recorded",
			swapIndex, len(result.swap_logs))
	}

	// And the replayed state must match the reported final state.
	final := generate_numbers_from_cube(result.final_state)
	replayed := generate_numbers_from_cube(state)
	for i := range final {
		if final[i] != replayed[i] {
			t.Fatalf("replayed final state differs from final_state at index %d", i)
		}
	}
}

// TestRestartLogRelation pins the arithmetic a consumer needs to size its
// scrubber: every log entry is either the initial value, a swap, or a restart.
func TestRestartLogRelation(t *testing.T) {
	cube := generate_cube_from_numbers(goldenInput)
	result := random_restart_hill_climbing(testRNG(), nil, cube, violated_magic_sum_count, 3)

	got := len(result.objective_function_logs)
	want := len(result.swap_logs) + len(result.restart_boundaries) + 1
	if got != want {
		t.Errorf("len(objective_function_logs) = %d, want %d (swaps=%d, restarts=%d, +1 initial)",
			got, want, len(result.swap_logs), len(result.restart_boundaries))
	}
}
