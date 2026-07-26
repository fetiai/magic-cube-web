package solver

import (
	"sort"
)

const n int = 5

// Magic Cube Constant
var magic_constant int = int((n * (n*n*n + 1)) / 2)

// Cube Generator
type Cube [][][]int
type Face [][]int

// var perfect_numbers := []int{25,16,80,104,90,115,98,4,1,97,42,111,85,2,75,66,72,27,102,48,67,18,119,106,5,91,77,71,6,70,52,64,117,69,13,30,118,21,123,23,26,39,92,44,114,116,17,14,73,95,47,61,45,76,86,107,43,38,33,94,89,68,63,58,37,32,93,88,83,19,40,50,81,65,79,31,53,112,109,10,12,82,34,87,100,103,3,105,8,96,113,57,9,62,74,56,120,55,49,35,121,108,7,20,59,29,28,122,125,11,51,15,41,124,84,78,54,99,24,60,36,110,46,22,101}
var number_list = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125}

func generate_cube_from_numbers(numbers []int) Cube {
	cube := Cube{}
	for i := range n {
		face := Face{}
		for j := range n {
			edge := []int{}
			for k := range n {
				edge = append(edge, numbers[i*n*n+j*n+k])
			}
			face = append(face, edge)
		}
		cube = append(cube, face)
	}
	return cube
}
func generate_numbers_from_cube(cube Cube) []int {
	numbers := []int{}
	for i := range n {
		for j := range n {
			for k := range n {
				numbers = append(numbers, cube[i][j][k])
			}
		}
	}
	return numbers
}
func cube_shift_x(cube Cube) Cube {
	shifted_cube := Cube{}
	for k := range n {
		face := Face{}
		for j := range n {
			edge := []int{}
			for i := n - 1; i >= 0; i-- {
				edge = append(edge, cube[i][j][k])
			}
			face = append(face, edge)
		}
		shifted_cube = append(shifted_cube, face)
	}
	return shifted_cube
}
func cube_shift_y(cube Cube) Cube {
	shifted_cube := Cube{}
	for j := range n {
		face := Face{}
		for i := n - 1; i >= 0; i-- {
			face = append(face, cube[i][j])
		}
		shifted_cube = append(shifted_cube, face)
	}
	return shifted_cube
}
func copy_numbers(numbers []int) []int {
	new_numbers := []int{}
	for i := range len(numbers) {
		new_numbers = append(new_numbers, numbers[i])
	}
	return new_numbers
}
func copy_cube(cube Cube) Cube {
	new_cube := Cube{}
	for i := range n {
		face := Face{}
		for j := range n {
			edge := []int{}
			for k := range n {
				edge = append(edge, cube[i][j][k])
			}
			face = append(face, edge)
		}
		new_cube = append(new_cube, face)
	}
	return new_cube
}
func generate_random_numbers() []int {
	random_numbers := copy_numbers(number_list)
	Shuffle(sort.IntSlice(random_numbers))
	return random_numbers
}
func generate_random_cube() Cube {
	return generate_cube_from_numbers(generate_random_numbers())
}
func randomize_cube(cube Cube) Cube {
	random_numbers := generate_numbers_from_cube(cube)
	Shuffle(sort.IntSlice(random_numbers))
	return generate_cube_from_numbers(random_numbers)
}

// Objective Function
