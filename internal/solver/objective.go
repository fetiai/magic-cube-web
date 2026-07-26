package solver

import (
	"math"
)

func cube_diagonal_sum(face Face) (int, int) { // Count 2 diagonals sum of cube face.
	first_diagonal_sum, second_diagonal_sum := 0, 0
	for i := range n { 
		first_diagonal_sum += face[i][i]
		second_diagonal_sum += face[i][4-i]
	}
	return first_diagonal_sum, second_diagonal_sum
}
func get_all_cube_sum(cube Cube) []int {
	total_sum := []int{} // row, col, depth, row, col, depth, 30 diagonals, 4 triagonals

	// Row, Column, Depth
	for i := range n { 
		for j := range n {
			row_sum := 0
			column_sum := 0
			depth_sum := 0
			for k := range n { 
				row_sum += cube[i][j][k]
				column_sum += cube[i][k][j]
				depth_sum += cube[k][i][j]
			}
			total_sum = append(total_sum, row_sum)
			total_sum = append(total_sum, column_sum)
			total_sum = append(total_sum, depth_sum)
		}
	}

	// Face Diagonal
	shift_x_cube := cube_shift_x(cube)
	shift_y_cube := cube_shift_y(cube)
	cube_orientation := [][][][]int{cube, shift_x_cube, shift_y_cube}
	for i, orientation := range cube_orientation {
		for j, face := range orientation {
			face_diagonal_sum_1, face_diagonal_sum_2 := cube_diagonal_sum(face)
			total_sum = append(total_sum, face_diagonal_sum_1)
			total_sum = append(total_sum, face_diagonal_sum_2)

			_, _ = i, j
		}
	}

	// Space Diagonal
	space_diagonal_sum_1, space_diagonal_sum_2, space_diagonal_sum_3, space_diagonal_sum_4 := 0, 0, 0, 0
	for i := range n {
		space_diagonal_sum_1 += cube[i][i][i]
		space_diagonal_sum_2 += cube[i][4-i][4-i]
		space_diagonal_sum_3 += cube[i][i][4-i]
		space_diagonal_sum_4 += cube[i][4-i][i]
	}
	total_sum = append(total_sum, space_diagonal_sum_1)
	total_sum = append(total_sum, space_diagonal_sum_2)
	total_sum = append(total_sum, space_diagonal_sum_3)
	total_sum = append(total_sum, space_diagonal_sum_4)

	return total_sum
}
/*
func generate_all_cube_shifts(cube Cube) []Cube {
	shifts := []Cube{}
	current_cube := copy_cube(cube)
	for i := range 3 {
		for j := range 3 {
			shifts = append(shifts, current_cube)
			current_cube = cube_shift_y(current_cube)
			_ = j
		}
		current_cube = copy_cube(cube)
		for k:= in range i+1 {
			current_cube = cube_shift_x(cube)
			_ = k
		}
		_ = i
	}
	return shifts
}
	*/
type ObjectiveFunction func(Cube) int
func violated_magic_sum_count(cube Cube) int {
	count := 0
	all_cube_sum := get_all_cube_sum(cube)
	max_sum := len(all_cube_sum)
	for i := range max_sum {
		if all_cube_sum[i] == magic_constant {
			count += 1
		}
	}
	return max_sum - count
}
func sum_of_magic_sum_differences(cube Cube) int {
	sum := 0
	all_cube_sum := get_all_cube_sum(cube)
	max_sum := len(all_cube_sum)
	for i := range max_sum {
		sum += int(math.Abs(float64(magic_constant - all_cube_sum[i])))
	}
	return sum
}

// Neighbor Generator
