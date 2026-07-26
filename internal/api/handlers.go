package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"

	"magic-cube/internal/jobs"
	"magic-cube/internal/solver"
)

// submitResponse is the 202 body: enough for a client to start polling.
type submitResponse struct {
	JobID       string            `json:"job_id"`
	Status      jobs.Status       `json:"status"`
	Algorithm   solver.Algorithm  `json:"algorithm"`
	Objective   solver.Objective  `json:"objective_function"`
	Seed        int64             `json:"seed"`
	SubmittedAt string            `json:"submitted_at"`
	Links       map[string]string `json:"links"`
}

// statusResponse is the polling body. It deliberately excludes the result,
// which can run to megabytes; a client polling every half second must not
// pay that cost on every request.
type statusResponse struct {
	JobID     string           `json:"job_id"`
	Status    jobs.Status      `json:"status"`
	Algorithm solver.Algorithm `json:"algorithm"`
	Objective solver.Objective `json:"objective_function"`
	Seed      int64            `json:"seed"`

	SubmittedAt string  `json:"submitted_at"`
	StartedAt   *string `json:"started_at"`
	FinishedAt  *string `json:"finished_at"`

	Progress *progressBody `json:"progress"`
	Error    *jobs.Failure `json:"error"`
}

type progressBody struct {
	Iteration      int `json:"iteration"`
	ObjectiveValue int `json:"current_objective_value"`
	ElapsedMS      int `json:"elapsed_ms"`
	// Fraction is null when the algorithm has no iteration bound, which is
	// the case for steepest ascent and sideways move: they stop at a local
	// optimum, so there is no denominator. Clients must show an
	// indeterminate indicator rather than treating null as zero.
	Fraction *float64 `json:"fraction"`
}

func (s *Server) handleSubmit(c fiber.Ctx) error {
	var request SolveRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return errMalformedJSON(err.Error())
	}

	solveRequest, problem := Validate(&request)
	if problem != nil {
		return problem
	}

	job, err := s.jobs.Submit(solveRequest)
	if err != nil {
		s.metrics.rejected.Add(1)
		return submitError(err)
	}
	s.metrics.submitted.Add(1)

	snapshot := job.Snapshot()
	c.Set("Location", "/api/v1/jobs/"+snapshot.ID)

	return c.Status(fiber.StatusAccepted).JSON(submitResponse{
		JobID:       snapshot.ID,
		Status:      snapshot.Status,
		Algorithm:   snapshot.Algorithm,
		Objective:   snapshot.Objective,
		Seed:        snapshot.Seed,
		SubmittedAt: formatTime(snapshot.SubmittedAt),
		Links: map[string]string{
			"self":   "/api/v1/jobs/" + snapshot.ID,
			"result": "/api/v1/jobs/" + snapshot.ID + "/result",
		},
	})
}

func (s *Server) handleJobStatus(c fiber.Ctx) error {
	job, err := s.jobs.Get(c.Params("id"))
	if err != nil {
		return errJobNotFound(c.Params("id"))
	}
	return c.JSON(toStatusResponse(job.Snapshot()))
}

func (s *Server) handleJobResult(c fiber.Ctx) error {
	id := c.Params("id")

	job, err := s.jobs.Get(id)
	if err != nil {
		return errJobNotFound(id)
	}

	snapshot := job.Snapshot()
	switch snapshot.Status {
	case jobs.StatusSucceeded:
		// fall through

	case jobs.StatusFailed:
		problem := newProblem(http.StatusConflict, CodeJobFailed, "The job failed")
		if snapshot.Failure != nil {
			return problem.withDetail("%s", snapshot.Failure.Message)
		}
		return problem

	case jobs.StatusCancelled:
		return newProblem(http.StatusConflict, CodeJobCancelled, "The job was cancelled").
			withDetail("the run was cancelled before it finished, so there is no result")

	default:
		return errResultNotReady(string(snapshot.Status))
	}

	result := job.Result()
	if result == nil {
		return errInternal("the job succeeded but carries no result")
	}

	return c.JSON(buildResultResponse(snapshot, result, parseMaxPoints(c)))
}

func (s *Server) handleJobCancel(c fiber.Ctx) error {
	id := c.Params("id")

	switch err := s.jobs.Cancel(id); {
	case err == nil:
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
			"job_id": id,
			"status": "cancelling",
			"detail": "cancellation is cooperative; the run stops at its next iteration",
		})

	case errors.Is(err, jobs.ErrNotFound):
		return errJobNotFound(id)

	case errors.Is(err, jobs.ErrNotCancellable):
		return newProblem(http.StatusConflict, CodeJobNotCancellable,
			"The job has already finished").
			withDetail("only queued or running jobs can be cancelled")

	default:
		return errInternal(err.Error())
	}
}

func (s *Server) handleJobList(c fiber.Ctx) error {
	snapshots := s.jobs.List()

	items := make([]statusResponse, len(snapshots))
	for i, snapshot := range snapshots {
		items[i] = toStatusResponse(snapshot)
	}

	return c.JSON(fiber.Map{"jobs": items, "count": len(items)})
}

func toStatusResponse(snapshot jobs.Snapshot) statusResponse {
	response := statusResponse{
		JobID:       snapshot.ID,
		Status:      snapshot.Status,
		Algorithm:   snapshot.Algorithm,
		Objective:   snapshot.Objective,
		Seed:        snapshot.Seed,
		SubmittedAt: formatTime(snapshot.SubmittedAt),
		StartedAt:   optionalTime(snapshot.StartedAt),
		FinishedAt:  optionalTime(snapshot.FinishedAt),
		Error:       snapshot.Failure,
	}

	if snapshot.Status == jobs.StatusRunning || snapshot.Progress.Iteration > 0 {
		response.Progress = &progressBody{
			Iteration:      snapshot.Progress.Iteration,
			ObjectiveValue: snapshot.Progress.ObjectiveValue,
			ElapsedMS:      snapshot.ElapsedMS(),
			Fraction:       snapshot.Progress.Fraction,
		}
	}

	return response
}

func submitError(err error) error {
	switch {
	case errors.Is(err, jobs.ErrQueueFull):
		problem := newProblem(http.StatusTooManyRequests, CodeQueueFull,
			"The work queue is full").
			withDetail("too many searches are already queued; retry shortly")
		return problem

	case errors.Is(err, jobs.ErrShuttingDown):
		return newProblem(http.StatusServiceUnavailable, CodeShuttingDown,
			"The server is shutting down").
			withDetail("no new work is being accepted")

	default:
		return errInternal(err.Error())
	}
}
