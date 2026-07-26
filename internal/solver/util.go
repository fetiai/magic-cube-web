package solver

import (
	"math"
	"math/rand/v2"
)

func weightedRandomChoiceFloat(arr []float64) int {
	// Calculate the total sum of all weights.
    sum := 0.0
    for _, val := range arr {
        sum += val
    }

	// Generate a random number in the range [0, sum).
	r := rand.Float64() * sum
   
    cumulative := 0.0

    for i, val := range arr {
        cumulative += val
        if r <= cumulative {
            return i
        }
    }

    return len(arr) - 1
}

// basic math
func isEven(num int) bool {
	return num % 2 == 0
}

// Primitives
// Floor Division
func fd(a, b int) int {
	return int(math.Floor(float64(a) / float64(b)))
}
type Shufflable interface {
	Len() int
	Swap(i, j int)
}
func Shuffle(s Shufflable) {
	for n := s.Len(); n > 0; n-- {
		s.Swap(rand.IntN(n), n-1)
	}
}
func randRange(min, max int) int {
    return rand.IntN(max-min) + min
}

// Cube Identity
// Cube Order
