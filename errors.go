package ravasta

import (
	"fmt"
	"net/http"
	"time"
)

// FieldError names one invalid input field (the envelope's "details").
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// APIError is any answer the API gave with a non-2xx status. It carries the
// envelope's fields so callers can branch on Code (stable, for programs)
// and log RequestID (what support needs).
type APIError struct {
	Status     int
	Code       string
	Message    string
	RequestID  string
	Details    []FieldError
	ResourceID string
	// RetryAfter is set on 429 answers that carried a Retry-After header.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("ravasta: %d %s: %s", e.Status, e.Code, e.Message)
	if e.RequestID != "" {
		s += " (request " + e.RequestID + ")"
	}
	return s
}

// The helpers below classify the error by status so callers need not
// compare numbers.

func (e *APIError) IsBadRequest() bool     { return e.Status == http.StatusBadRequest }
func (e *APIError) IsAuthentication() bool { return e.Status == http.StatusUnauthorized }
func (e *APIError) IsPermission() bool     { return e.Status == http.StatusForbidden }
func (e *APIError) IsNotFound() bool       { return e.Status == http.StatusNotFound }
func (e *APIError) IsConflict() bool       { return e.Status == http.StatusConflict }
func (e *APIError) IsValidation() bool     { return e.Status == http.StatusUnprocessableEntity }
func (e *APIError) IsRateLimit() bool      { return e.Status == http.StatusTooManyRequests }
func (e *APIError) IsServer() bool         { return e.Status >= 500 }

// ConnectionError means no usable HTTP answer arrived: DNS, TCP, TLS or a
// timeout. It wraps the underlying error.
type ConnectionError struct{ Err error }

func (e *ConnectionError) Error() string { return "ravasta: connection failed: " + e.Err.Error() }
func (e *ConnectionError) Unwrap() error { return e.Err }
