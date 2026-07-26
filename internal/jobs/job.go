// Package jobs runs solver requests asynchronously.
//
// The searches are CPU-bound and can run for seconds to minutes: steepest
// ascent evaluates up to 7750 neighbours per step, and annealing at a
// cooling rate near 1 runs tens of thousands of iterations. Holding an HTTP
// connection open for that long invites proxy and client timeouts and gives
// no way to cancel or observe the work, so submissions return an identifier
// and the run proceeds in the background.
package jobs

import (
	"sync"
	"time"

	"magic-cube/internal/solver"
)

// Status is where a job is in its lifecycle.
type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

// Terminal reports whether the status is final.
func (s Status) Terminal() bool {
	return s == StatusSucceeded || s == StatusFailed || s == StatusCancelled
}

// Failure explains why a job did not succeed.
type Failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Failure codes.
const (
	FailureTimeout      = "job_timeout"
	FailureQueueTimeout = "queue_timeout"
	FailureInternal     = "internal_error"
)

// Job is one submitted run and everything observable about it.
//
// Fields are guarded by mu because the worker goroutine writes progress
// while HTTP handlers read it.
type Job struct {
	mu sync.RWMutex

	id      string
	request solver.Request

	status   Status
	progress solver.Progress
	failure  *Failure
	result   *solver.Result

	submittedAt time.Time
	startedAt   time.Time
	finishedAt  time.Time

	cancel func()
}

// Snapshot is a consistent, copy-safe view of a job.
type Snapshot struct {
	ID        string
	Algorithm solver.Algorithm
	Objective solver.Objective
	Seed      int64

	Status   Status
	Progress solver.Progress
	Failure  *Failure

	SubmittedAt time.Time
	StartedAt   time.Time
	FinishedAt  time.Time
}

// ElapsedMS is how long the job has been running, or ran for.
func (s Snapshot) ElapsedMS() int {
	if s.StartedAt.IsZero() {
		return 0
	}
	end := s.FinishedAt
	if end.IsZero() {
		end = time.Now()
	}
	return int(end.Sub(s.StartedAt).Milliseconds())
}

func (j *Job) Snapshot() Snapshot {
	j.mu.RLock()
	defer j.mu.RUnlock()

	return Snapshot{
		ID:          j.id,
		Algorithm:   j.request.Algorithm,
		Objective:   j.request.Objective,
		Seed:        j.request.Seed,
		Status:      j.status,
		Progress:    j.progress,
		Failure:     j.failure,
		SubmittedAt: j.submittedAt,
		StartedAt:   j.startedAt,
		FinishedAt:  j.finishedAt,
	}
}

// Result returns the finished result, or nil if the job has not succeeded.
func (j *Job) Result() *solver.Result {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.result
}

// ID returns the job's identifier.
func (j *Job) ID() string {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.id
}

func (j *Job) setStatus(status Status) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = status
}

func (j *Job) markRunning() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = StatusRunning
	j.startedAt = time.Now()
}

func (j *Job) markSucceeded(result *solver.Result) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = StatusSucceeded
	j.result = result
	j.finishedAt = time.Now()
}

func (j *Job) markFailed(code, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status = StatusFailed
	j.failure = &Failure{Code: code, Message: message}
	j.finishedAt = time.Now()
}

func (j *Job) markCancelled() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.status.Terminal() {
		return
	}
	j.status = StatusCancelled
	j.finishedAt = time.Now()
}

func (j *Job) recordProgress(progress solver.Progress) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.progress = progress
}
