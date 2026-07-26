package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// Config carries the settings the HTTP layer needs.
type Config struct {
	Port         int
	CORSOrigins  []string
	MaxBodyBytes int
	Logger       *slog.Logger
}

// Server owns the Fiber app and the handlers.
type Server struct {
	app    *fiber.App
	logger *slog.Logger
}

// New builds the HTTP server.
func New(config Config) *Server {
	if config.Logger == nil {
		config.Logger = slog.Default()
	}
	if config.MaxBodyBytes == 0 {
		config.MaxBodyBytes = 1 << 20
	}

	app := fiber.New(fiber.Config{
		BodyLimit:    config.MaxBodyBytes,
		ErrorHandler: errorHandler,
	})

	server := &Server{app: app, logger: config.Logger}

	app.Use(requestid.New())

	// Recovery is not optional here. The solver is a large body of code that
	// returns no errors and can panic on input shapes validation does not
	// anticipate; without this a single bad request would take down the
	// process.
	app.Use(recover.New())

	app.Use(cors.New(cors.Config{
		AllowOrigins: config.CORSOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
	}))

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
	v1 := s.app.Group("/api/v1")
	v1.Get("/algorithms", s.handleAlgorithms)
	v1.Post("/solve", s.handleSolve)
}

func (s *Server) handleAlgorithms(c fiber.Ctx) error {
	return c.JSON(describeAlgorithms())
}

// handleSolve validates a submission. Execution is handled by the job layer;
// this establishes that the request is well-formed and would run.
func (s *Server) handleSolve(c fiber.Ctx) error {
	var request SolveRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return errMalformedJSON(err.Error())
	}

	solveRequest, problem := Validate(&request)
	if problem != nil {
		return problem
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"algorithm":          solveRequest.Algorithm,
		"objective_function": solveRequest.Objective,
		"seed":               solveRequest.Seed,
		"accepted":           true,
	})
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

	return errInternal(err.Error())
}
