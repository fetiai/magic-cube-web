package solver

import (
	"context"
	"sync/atomic"
)

// Progress is a snapshot of a run in flight.
type Progress struct {
	Iteration      int
	ObjectiveValue int
	// Fraction is how far along the run is, or nil when no bound exists.
	// Steepest ascent and sideways move stop at a local optimum rather than
	// after a known number of steps, so there is no denominator for them and
	// a caller must show an indeterminate indicator.
	Fraction *float64
}

// ProgressFunc receives progress updates. It is called from the goroutine
// running the search, so it must not block.
type ProgressFunc func(Progress)

// runControl carries cancellation and progress reporting into the algorithm
// loops. The searches are CPU-bound and single-threaded with no I/O, so
// there is no natural point at which a cancelled context would take effect;
// each loop has to check explicitly.
type runControl struct {
	ctx        context.Context
	onProgress ProgressFunc

	// total is the iteration count the run is bounded by, or 0 when
	// unbounded.
	total int

	cancelled atomic.Bool
	iteration int
}

func newRunControl(ctx context.Context, onProgress ProgressFunc, total int) *runControl {
	if ctx == nil {
		ctx = context.Background()
	}
	return &runControl{ctx: ctx, onProgress: onProgress, total: total}
}

// tick records one completed iteration and reports whether the search should
// stop. Every algorithm's main loop calls it once per pass.
//
// Cancellation is cooperative: a loop that never called this could not be
// interrupted, and a request to cancel would hang until the search finished
// on its own.
func (c *runControl) tick(objectiveValue int) bool {
	if c == nil {
		return false
	}

	c.iteration++

	select {
	case <-c.ctx.Done():
		c.cancelled.Store(true)
		return true
	default:
	}

	if c.onProgress != nil {
		progress := Progress{Iteration: c.iteration, ObjectiveValue: objectiveValue}
		if c.total > 0 {
			fraction := float64(c.iteration) / float64(c.total)
			if fraction > 1 {
				fraction = 1
			}
			progress.Fraction = &fraction
		}
		c.onProgress(progress)
	}

	return false
}

// wasCancelled reports whether the run stopped because the context ended,
// rather than because the search converged.
func (c *runControl) wasCancelled() bool {
	return c != nil && c.cancelled.Load()
}
