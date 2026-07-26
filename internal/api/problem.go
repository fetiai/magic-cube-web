package api

import (
	"fmt"
	"net/http"
)

// Problem is an RFC 9457 problem details object. It is the single error
// shape the API returns, so clients have one thing to parse.
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`

	// Code is the stable, machine-readable identifier. Clients branch on
	// this; Title is prose and may be reworded.
	Code string `json:"code"`

	RequestID string `json:"request_id,omitempty"`

	// Errors carries per-field detail for validation failures.
	Errors []FieldError `json:"errors,omitempty"`
}

// FieldError points at the specific input that was rejected.
type FieldError struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
	Value any    `json:"value,omitempty"`
}

func (p *Problem) Error() string {
	return fmt.Sprintf("%s: %s", p.Code, p.Title)
}

// Error codes. These are part of the API contract.
const (
	CodeMalformedJSON       = "malformed_json"
	CodeUnknownAlgorithm    = "unknown_algorithm"
	CodeUnknownObjective    = "unknown_objective_function"
	CodeUnknownParameter    = "unknown_parameter"
	CodeMissingField        = "missing_required_field"
	CodeInvalidStateLength  = "invalid_state_length"
	CodeInvalidPermutation  = "invalid_permutation"
	CodeParameterOutOfRange = "parameter_out_of_range"
	CodeInvalidCombination  = "invalid_parameter_combination"
	CodePayloadTooLarge     = "payload_too_large"
	CodeJobNotFound         = "job_not_found"
	CodeResultNotReady      = "result_not_ready"
	CodeJobFailed           = "job_failed"
	CodeJobCancelled        = "job_cancelled"
	CodeJobNotCancellable   = "job_not_cancellable"
	CodeQueueFull           = "queue_full"
	CodeRateLimited         = "rate_limited"
	CodeShuttingDown        = "shutting_down"
	CodeInternalError       = "internal_error"
)

// typeBase is the documentation namespace for error types. It is a URI used
// as an identifier; it does not need to resolve.
const typeBase = "https://github.com/fetiai/magic-cube/docs/errors#"

func newProblem(status int, code, title string) *Problem {
	return &Problem{
		Type:   typeBase + code,
		Title:  title,
		Status: status,
		Code:   code,
	}
}

func badRequest(code, title string) *Problem {
	return newProblem(http.StatusBadRequest, code, title)
}

// withDetail returns a copy carrying a human-readable explanation.
func (p *Problem) withDetail(format string, args ...any) *Problem {
	clone := *p
	clone.Detail = fmt.Sprintf(format, args...)
	return &clone
}

// withField returns a copy carrying one field-level error.
func (p *Problem) withField(field, issue string, value any) *Problem {
	clone := *p
	clone.Errors = append(append([]FieldError(nil), p.Errors...), FieldError{
		Field: field,
		Issue: issue,
		Value: value,
	})
	return &clone
}

// Constructors for the errors raised in more than one place.

func errMalformedJSON(detail string) *Problem {
	return badRequest(CodeMalformedJSON, "Request body is not valid JSON").
		withDetail("%s", detail)
}

func errUnknownAlgorithm(got string, known []string) *Problem {
	return badRequest(CodeUnknownAlgorithm, "Unknown algorithm").
		withDetail("%q is not a supported algorithm; expected one of %v", got, known).
		withField("algorithm", "unknown_value", got)
}

func errUnknownObjective(got string, known []string) *Problem {
	return badRequest(CodeUnknownObjective, "Unknown objective function").
		withDetail("%q is not a supported objective function; expected one of %v", got, known).
		withField("objective_function", "unknown_value", got)
}

func errMissingField(field string) *Problem {
	return badRequest(CodeMissingField, "A required field is missing").
		withDetail("%s is required", field).
		withField(field, "missing", nil)
}

func errJobNotFound(id string) *Problem {
	return newProblem(http.StatusNotFound, CodeJobNotFound, "Job not found").
		withDetail("no job with id %q; it may have expired and been evicted", id)
}

func errResultNotReady(status string) *Problem {
	return newProblem(http.StatusConflict, CodeResultNotReady, "Result is not ready").
		withDetail("the job is %s; poll the job until it has succeeded", status)
}

func errInternal(detail string) *Problem {
	return newProblem(http.StatusInternalServerError, CodeInternalError,
		"An unexpected error occurred").withDetail("%s", detail)
}
