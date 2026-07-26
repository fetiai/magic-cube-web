package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"runtime/debug"
	"sort"
	"sync"
	"time"

	"magic-cube/internal/solver"
)

// Errors returned by the manager.
var (
	ErrNotFound       = errors.New("jobs: no such job")
	ErrQueueFull      = errors.New("jobs: queue is full")
	ErrNotCancellable = errors.New("jobs: job is already finished")
	ErrShuttingDown   = errors.New("jobs: server is shutting down")
)

// Observer receives job outcomes, so the HTTP layer can count them without
// the job package needing to know about metrics.
type Observer interface {
	JobSucceeded(durationMS int)
	JobFailed()
	JobCancelled()
}

// Config tunes the manager.
type Config struct {
	// Observer is notified as jobs finish. Optional.
	Observer Observer

	// Workers is how many searches run at once. The work is CPU-bound with
	// no I/O to overlap, so this is sized from cores rather than from
	// expected concurrency: oversubscribing turns one slow run into several.
	Workers int

	// QueueSize bounds how many submissions may wait. A bounded queue means
	// overload is reported immediately as a 429 rather than absorbed into
	// ever-growing latency.
	QueueSize int

	// JobTimeout bounds a single run. Steepest ascent and sideways move have
	// no iteration cap of their own, so this is their only backstop.
	JobTimeout time.Duration

	// Retention is how long a finished job stays readable before eviction.
	Retention time.Duration

	// MaxJobs caps stored jobs regardless of retention.
	MaxJobs int

	Logger *slog.Logger
}

func (c *Config) applyDefaults() {
	if c.Workers <= 0 {
		c.Workers = max(1, runtime.NumCPU()-1)
	}
	if c.QueueSize <= 0 {
		c.QueueSize = 64
	}
	if c.JobTimeout <= 0 {
		c.JobTimeout = 10 * time.Minute
	}
	if c.Retention <= 0 {
		c.Retention = time.Hour
	}
	if c.MaxJobs <= 0 {
		c.MaxJobs = 1000
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Manager owns the job store and the worker pool.
type Manager struct {
	config Config

	mu   sync.RWMutex
	jobs map[string]*Job

	queue    chan *Job
	wg       sync.WaitGroup
	stopOnce sync.Once
	stopped  chan struct{}

	nextID atomic64
}

// New starts a manager and its workers.
func New(config Config) *Manager {
	config.applyDefaults()

	manager := &Manager{
		config:  config,
		jobs:    make(map[string]*Job),
		queue:   make(chan *Job, config.QueueSize),
		stopped: make(chan struct{}),
	}

	for i := range config.Workers {
		manager.wg.Add(1)
		go manager.worker(i)
	}

	manager.wg.Add(1)
	go manager.evictLoop()

	return manager
}

// Submit queues a run and returns its job.
func (m *Manager) Submit(request solver.Request) (*Job, error) {
	select {
	case <-m.stopped:
		return nil, ErrShuttingDown
	default:
	}

	job := &Job{
		id:          m.newID(),
		request:     request,
		status:      StatusQueued,
		submittedAt: time.Now(),
	}

	m.mu.Lock()
	m.jobs[job.id] = job
	m.mu.Unlock()

	select {
	case m.queue <- job:
		m.config.Logger.Info("job submitted",
			"job_id", job.id, "algorithm", request.Algorithm)
		return job, nil
	default:
		// The queue is full. Remove the job again rather than leaving an
		// orphan that will never run.
		m.mu.Lock()
		delete(m.jobs, job.id)
		m.mu.Unlock()
		return nil, ErrQueueFull
	}
}

// Get returns a job by id.
func (m *Manager) Get(id string) (*Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	job, ok := m.jobs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return job, nil
}

// Cancel asks a job to stop. Cancellation is cooperative: the search checks
// for it once per iteration, so it takes effect shortly rather than at once.
func (m *Manager) Cancel(id string) error {
	job, err := m.Get(id)
	if err != nil {
		return err
	}

	job.mu.Lock()
	if job.status.Terminal() {
		job.mu.Unlock()
		return ErrNotCancellable
	}
	cancel := job.cancel
	queued := job.status == StatusQueued
	job.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if queued {
		// Nothing is running it yet, so nothing will observe the context.
		// Mark it now; the worker skips already-terminal jobs.
		job.markCancelled()
	}

	m.config.Logger.Info("job cancelled", "job_id", id)
	return nil
}

// List returns snapshots of all jobs, newest first.
func (m *Manager) List() []Snapshot {
	m.mu.RLock()
	jobs := make([]*Job, 0, len(m.jobs))
	for _, job := range m.jobs {
		jobs = append(jobs, job)
	}
	m.mu.RUnlock()

	snapshots := make([]Snapshot, len(jobs))
	for i, job := range jobs {
		snapshots[i] = job.Snapshot()
	}
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].SubmittedAt.After(snapshots[j].SubmittedAt)
	})
	return snapshots
}

// Shutdown stops accepting work and waits for running jobs, up to grace.
func (m *Manager) Shutdown(grace time.Duration) {
	m.stopOnce.Do(func() {
		close(m.stopped)
		close(m.queue)
	})

	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(grace):
		m.config.Logger.Warn("shutdown grace expired with jobs still running")
	}
}

func (m *Manager) worker(index int) {
	defer m.wg.Done()

	for job := range m.queue {
		// A job cancelled while queued has nothing to run.
		if job.Snapshot().Status.Terminal() {
			continue
		}
		m.run(job, index)
	}
}

func (m *Manager) run(job *Job, worker int) {
	ctx, cancel := context.WithTimeout(context.Background(), m.config.JobTimeout)
	defer cancel()

	job.mu.Lock()
	job.cancel = cancel
	job.mu.Unlock()

	job.markRunning()

	// The solver returns no errors of its own and is a large body of code
	// that can panic on shapes validation did not anticipate. A panic here
	// runs on the worker goroutine, where Fiber's recovery middleware cannot
	// reach it, so it would take down the process rather than one request.
	defer func() {
		if recovered := recover(); recovered != nil {
			m.config.Logger.Error("job panicked",
				"job_id", job.ID(), "worker", worker,
				"panic", recovered, "stack", string(debug.Stack()))
			job.markFailed(FailureInternal,
				fmt.Sprintf("the search failed unexpectedly: %v", recovered))
		}
	}()

	result, err := solver.RunWithProgress(ctx, job.request, job.recordProgress)

	switch {
	case err == nil:
		job.markSucceeded(result)
		if m.config.Observer != nil {
			m.config.Observer.JobSucceeded(result.DurationMS)
		}
		m.config.Logger.Info("job succeeded",
			"job_id", job.ID(),
			"algorithm", job.request.Algorithm,
			"duration_ms", result.DurationMS,
			"final_objective_value", result.FinalValue,
			"solved", result.Solved)

	case errors.Is(err, solver.ErrCancelled):
		// Distinguish a timeout from an explicit cancellation: both cancel
		// the context, but they mean different things to the caller.
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			job.markFailed(FailureTimeout,
				fmt.Sprintf("the search exceeded the %s limit", m.config.JobTimeout))
			if m.config.Observer != nil {
				m.config.Observer.JobFailed()
			}
			m.config.Logger.Warn("job timed out",
				"job_id", job.ID(), "limit", m.config.JobTimeout)
		} else {
			job.markCancelled()
			if m.config.Observer != nil {
				m.config.Observer.JobCancelled()
			}
		}

	default:
		job.markFailed(FailureInternal, err.Error())
		if m.config.Observer != nil {
			m.config.Observer.JobFailed()
		}
		m.config.Logger.Error("job failed", "job_id", job.ID(), "error", err)
	}
}

// evictLoop drops finished jobs once they age out, so a long-running server
// does not accumulate results forever.
func (m *Manager) evictLoop() {
	defer m.wg.Done()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopped:
			return
		case <-ticker.C:
			m.evict()
		}
	}
}

func (m *Manager) evict() {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := time.Now().Add(-m.config.Retention)

	for id, job := range m.jobs {
		snapshot := job.Snapshot()
		if snapshot.Status.Terminal() && snapshot.FinishedAt.Before(cutoff) {
			delete(m.jobs, id)
		}
	}

	if len(m.jobs) <= m.config.MaxJobs {
		return
	}

	// Over the cap: drop the oldest finished jobs first. Running jobs are
	// never evicted, since something is still waiting on them.
	type aged struct {
		id       string
		finished time.Time
	}
	var finished []aged
	for id, job := range m.jobs {
		snapshot := job.Snapshot()
		if snapshot.Status.Terminal() {
			finished = append(finished, aged{id, snapshot.FinishedAt})
		}
	}
	sort.Slice(finished, func(i, j int) bool {
		return finished[i].finished.Before(finished[j].finished)
	})

	excess := len(m.jobs) - m.config.MaxJobs
	for i := 0; i < excess && i < len(finished); i++ {
		delete(m.jobs, finished[i].id)
	}
}
