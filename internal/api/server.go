package api

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"magic-cube/internal/jobs"
)

// frontendURL is where a browser landing on the service root is sent. The
// API serves no pages of its own, so the root is only ever reached by a
// person, and the useful answer for a person is the front end.
const frontendURL = "https://fetiai.github.io/magic-cube/"

// Config carries the settings the HTTP layer needs.
type Config struct {
	Port          int
	CORSOrigins   []string
	MaxBodyBytes  int
	RateLimit     int
	ShutdownGrace time.Duration

	LogLevel  slog.Level
	LogFormat string

	Logger *slog.Logger
	Jobs   jobs.Config
}

// Server owns the Fiber app and the handlers.
type Server struct {
	app    *fiber.App
	logger *slog.Logger
	jobs   *jobs.Manager

	metrics   metrics
	startedAt time.Time
	draining  atomic.Bool

	shutdownGrace time.Duration
}

// New builds the HTTP server.
func New(config Config) *Server {
	if config.Logger == nil {
		config.Logger = slog.Default()
	}
	if config.MaxBodyBytes == 0 {
		config.MaxBodyBytes = defaultMaxBodyBytes
	}
	if config.ShutdownGrace == 0 {
		config.ShutdownGrace = defaultShutdownGrace
	}
	config.Jobs.Logger = config.Logger

	app := fiber.New(fiber.Config{
		BodyLimit:    config.MaxBodyBytes,
		ErrorHandler: errorHandler,
	})

	server := &Server{
		app:           app,
		logger:        config.Logger,
		startedAt:     time.Now(),
		shutdownGrace: config.ShutdownGrace,
	}

	// The manager reports outcomes back so they can be counted, without the
	// job package needing to know that metrics exist.
	config.Jobs.Observer = server
	server.jobs = jobs.New(config.Jobs)

	app.Use(requestid.New())

	// Recovery is not optional here. The solver is a large body of code that
	// returns no errors and can panic on input shapes validation does not
	// anticipate; without this a single bad request would take down the
	// process.
	app.Use(recover.New())

	app.Use(server.requestLogger())

	app.Use(cors.New(cors.Config{
		AllowOrigins: config.CORSOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
	}))

	if config.RateLimit > 0 {
		app.Use(limiter.New(limiter.Config{
			Max:        config.RateLimit,
			Expiration: time.Minute,
			// Polling is the intended way to follow a job, and at a sensible
			// interval it alone would exhaust a per-minute budget. Exempting
			// reads keeps the limit on what is actually expensive: starting
			// new searches.
			Next: func(c fiber.Ctx) bool {
				return c.Method() == fiber.MethodGet
			},
			LimitReached: func(c fiber.Ctx) error {
				return newProblem(fiber.StatusTooManyRequests, CodeRateLimited,
					"Too many requests").
					withDetail("the limit is %d submissions per minute", config.RateLimit)
			},
		}))
	}

	// Responses are large and highly repetitive numeric JSON, which
	// compresses extremely well.
	app.Use(compress.New())

	server.routes()
	return server
}

// App exposes the Fiber app, for tests and for the listener.
func (s *Server) App() *fiber.App { return s.app }

// Listen serves on the given port and blocks.
func (s *Server) Listen(port int) error {
	return s.app.Listen(fmt.Sprintf(":%d", port))
}

func (s *Server) routes() {
	s.app.Get("/", s.handleRoot)

	s.app.Get("/livez", s.handleLive)
	s.app.Get("/readyz", s.handleReady)
	s.app.Get("/startupz", s.handleStartup)
	s.app.Get("/metrics", s.handleMetrics)

	v1 := s.app.Group("/api/v1")
	v1.Get("/algorithms", s.handleAlgorithms)
	v1.Post("/solve", s.handleSubmit)
	v1.Get("/jobs", s.handleJobList)
	v1.Get("/jobs/:id", s.handleJobStatus)
	v1.Get("/jobs/:id/result", s.handleJobResult)
	v1.Delete("/jobs/:id", s.handleJobCancel)
}

// Shutdown drains in order: stop accepting work, report unready, let running
// searches finish within the grace period, then close the listener.
func (s *Server) Shutdown() error {
	s.draining.Store(true)
	s.logger.Info("draining", "grace", s.shutdownGrace)

	s.jobs.Shutdown(s.shutdownGrace)
	return s.app.ShutdownWithTimeout(s.shutdownGrace)
}

// handleRoot sends the root to the front end.
//
// The redirect is temporary rather than permanent so that changing the front
// end's address is a deploy, not a fight with every browser cache that has
// already pinned the old one.
func (s *Server) handleRoot(c fiber.Ctx) error {
	return c.Redirect().Status(fiber.StatusFound).To(frontendURL)
}

func (s *Server) handleAlgorithms(c fiber.Ctx) error {
	return c.JSON(describeAlgorithms())
}

// requestLogger records one line per request.
//
// It never logs a request or response body: a cube state is 125 numbers and
// a swap log can hold thousands, so bodies would swamp the log while adding
// nothing an operator needs.
func (s *Server) requestLogger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()

		// Probes and metrics scrapes are frequent and uninteresting, and
		// readiness deliberately answers 503 while draining. Logging them
		// would both swamp the log and raise false alarms for a shutdown
		// that is going exactly to plan.
		if isOperationalPath(c.Path()) {
			return err
		}

		attributes := []any{
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", requestid.FromContext(c),
		}

		switch {
		case status >= 500:
			s.logger.Error("request failed", attributes...)
		case status >= 400:
			// A rejected request is the client's error, not the server's.
			s.logger.Debug("request rejected", attributes...)
		default:
			s.logger.Info("request", attributes...)
		}
		return err
	}
}

// errorHandler renders every error as an RFC 9457 problem document, so
// clients never have to handle two error shapes.
func errorHandler(c fiber.Ctx, err error) error {
	problem := toProblem(err)
	problem.Instance = c.Path()
	problem.RequestID = requestid.FromContext(c)

	// RFC 9457 defines its own media type. Passing it to JSON is the only way
	// to set it here: c.JSON would otherwise overwrite a header set earlier.
	return c.Status(problem.Status).JSON(problem, "application/problem+json")
}

func toProblem(err error) *Problem {
	var problem *Problem
	if errors.As(err, &problem) {
		clone := *problem
		return &clone
	}

	var fiberError *fiber.Error
	if errors.As(err, &fiberError) {
		switch fiberError.Code {
		case fiber.StatusRequestEntityTooLarge:
			return newProblem(fiberError.Code, CodePayloadTooLarge,
				"Request body is too large")
		case fiber.StatusNotFound:
			return newProblem(fiberError.Code, "not_found", "No such endpoint")
		case fiber.StatusMethodNotAllowed:
			return newProblem(fiberError.Code, "method_not_allowed",
				"Method not allowed for this endpoint")
		default:
			return newProblem(fiberError.Code, CodeInternalError, fiberError.Message)
		}
	}

	// Body-limit rejections surface as a plain error rather than a
	// fiber.Error on some paths.
	if strings.Contains(err.Error(), "body size exceeds") {
		return newProblem(fiber.StatusRequestEntityTooLarge, CodePayloadTooLarge,
			"Request body is too large")
	}

	return errInternal(err.Error())
}

// isOperationalPath reports whether a path is a probe or metrics endpoint
// rather than part of the API surface.
func isOperationalPath(path string) bool {
	switch path {
	case "/livez", "/readyz", "/startupz", "/metrics":
		return true
	}
	return false
}
