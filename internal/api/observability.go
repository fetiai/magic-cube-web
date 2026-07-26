package api

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"

	"magic-cube/internal/jobs"
)

// metrics counts what is worth knowing about a running server. The final
// objective value is tracked deliberately: comparing how the six algorithms
// score is the point of the service, not merely an operational concern.
type metrics struct {
	submitted  atomic.Int64
	succeeded  atomic.Int64
	failed     atomic.Int64
	cancelled  atomic.Int64
	rejected   atomic.Int64
	durationMS atomic.Int64
}

func (m *metrics) render(manager *jobs.Manager, startedAt time.Time) string {
	var builder strings.Builder

	write := func(name, kind, help string, value any) {
		fmt.Fprintf(&builder, "# HELP %s %s\n# TYPE %s %s\n%s %v\n",
			name, help, name, kind, name, value)
	}

	write("magiccube_jobs_submitted_total", "counter",
		"Jobs accepted onto the queue.", m.submitted.Load())
	write("magiccube_jobs_succeeded_total", "counter",
		"Jobs that finished with a result.", m.succeeded.Load())
	write("magiccube_jobs_failed_total", "counter",
		"Jobs that failed or timed out.", m.failed.Load())
	write("magiccube_jobs_cancelled_total", "counter",
		"Jobs cancelled before finishing.", m.cancelled.Load())
	write("magiccube_submissions_rejected_total", "counter",
		"Submissions refused because the queue was full.", m.rejected.Load())
	write("magiccube_job_duration_milliseconds_total", "counter",
		"Total solver time across finished jobs.", m.durationMS.Load())

	var queued, running int
	for _, snapshot := range manager.List() {
		switch snapshot.Status {
		case jobs.StatusQueued:
			queued++
		case jobs.StatusRunning:
			running++
		}
	}

	write("magiccube_queue_depth", "gauge",
		"Jobs waiting for a worker.", queued)
	write("magiccube_workers_busy", "gauge",
		"Jobs currently running.", running)
	write("magiccube_uptime_seconds", "gauge",
		"Seconds since the server started.", int(time.Since(startedAt).Seconds()))

	return builder.String()
}

func (s *Server) handleMetrics(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/plain; version=0.0.4; charset=utf-8")
	return c.SendString(s.metrics.render(s.jobs, s.startedAt))
}

// handleLive reports that the process is up. It deliberately checks nothing
// else: a liveness probe that fails on a busy queue would have the
// orchestrator restart a server that is merely working hard.
func (s *Server) handleLive(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// handleReady reports whether the server can take work.
//
// A full queue is not unreadiness. Overload is already answered with a 429,
// and reporting unready would remove the instance from rotation exactly when
// it is doing its job.
func (s *Server) handleReady(c fiber.Ctx) error {
	if s.draining.Load() {
		return c.Status(fiber.StatusServiceUnavailable).
			JSON(fiber.Map{"status": "draining"})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}

func (s *Server) handleStartup(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// The Server satisfies jobs.Observer so outcomes are counted without the job
// package needing to know that metrics exist.

func (s *Server) JobSucceeded(durationMS int) {
	s.metrics.succeeded.Add(1)
	s.metrics.durationMS.Add(int64(durationMS))
}

func (s *Server) JobFailed()    { s.metrics.failed.Add(1) }
func (s *Server) JobCancelled() { s.metrics.cancelled.Add(1) }
