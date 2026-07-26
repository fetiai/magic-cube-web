package solver

import "math/rand/v2"

// RNG is the single source of randomness for a solver run.
//
// The algorithms previously called the math/rand/v2 package-level functions.
// Unlike v1, those are always randomly seeded at process start and there is
// no rand.Seed, so a run could never be reproduced. Threading an explicit
// source through every call site instead means a run is fully determined by
// its input cube, its parameters and its seed, which is what makes results
// reproducible and the algorithms testable.
type RNG struct {
	*rand.Rand
}

// NewRNG returns a source seeded deterministically from seed. The same seed
// always produces the same sequence.
func NewRNG(seed int64) *RNG {
	return &RNG{rand.New(rand.NewPCG(uint64(seed), uint64(seed)>>32))}
}

// shuffle randomises the order of numbers in place.
//
// This replaces a bespoke Shufflable interface that existed only so a
// []int could be shuffled via sort.IntSlice. rand.Rand.Shuffle does the same
// job, takes the swap function directly, and keeps the source explicit.
func (r *RNG) shuffle(numbers []int) {
	r.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})
}

// intRange returns a value in [min, max).
func (r *RNG) intRange(min, max int) int {
	return r.IntN(max-min) + min
}

// weightedChoice returns an index into weights, chosen with probability
// proportional to each weight.
func (r *RNG) weightedChoice(weights []float64) int {
	sum := 0.0
	for _, value := range weights {
		sum += value
	}

	target := r.Float64() * sum

	cumulative := 0.0
	for i, value := range weights {
		cumulative += value
		if target <= cumulative {
			return i
		}
	}

	return len(weights) - 1
}
