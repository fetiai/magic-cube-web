package solver

import "math"

// basic math
func isEven(num int) bool {
	return num%2 == 0
}

// Primitives
// Floor Division
func fd(a, b int) int {
	return int(math.Floor(float64(a) / float64(b)))
}

// Cube Identity
// Cube Order
