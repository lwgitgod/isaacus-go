package isaacus

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// IsaacusError is the base of every error this package returns. Match any of the
// error types below with [errors.As]; a *RateLimitError, for example, also matches
// *APIStatusError, *APIError and *IsaacusError.
type IsaacusError struct {
	Message string
}

func (e *IsaacusError) Error() string { return e.Message }

// APIError is the base of every error about a request.
type APIError struct {
	*IsaacusError
	// Request is the request that failed.
	Request *http.Request
	// Body is the decoded JSON of the response, the response text if it is not
	// JSON, or nil if there was no response.
	Body any
}

func (e *APIError) Unwrap() error { return e.IsaacusError }

// APIResponseValidationError means the API answered with success but the body did
// not match the expected type.
type APIResponseValidationError struct {
	*APIError
	Response   *http.Response
	StatusCode int
	// Cause is the decoding error, if there was one.
	Cause error
}

func (e *APIResponseValidationError) Error() string {
	if e.Cause != nil {
		return e.Message + " " + e.Cause.Error()
	}
	return e.Message
}

func (e *APIResponseValidationError) Unwrap() []error { return unwrapWith(e.APIError, e.Cause) }

// APIStatusError means the API answered with a status other than 2xx.
type APIStatusError struct {
	*APIError
	// Response is the response. Its body can still be read.
	Response   *http.Response
	StatusCode int
}

func (e *APIStatusError) Unwrap() error { return e.APIError }

// APIConnectionError means no complete response was received.
type APIConnectionError struct {
	*APIError
	// Cause is the underlying network error.
	Cause error
}

func (e *APIConnectionError) Error() string {
	if e.Cause != nil {
		return strings.TrimSuffix(e.Message, ".") + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *APIConnectionError) Unwrap() []error { return unwrapWith(e.APIError, e.Cause) }

// APITimeoutError means the request timed out. It also matches *APIConnectionError.
type APITimeoutError struct{ *APIConnectionError }

func (e *APITimeoutError) Unwrap() error { return e.APIConnectionError }

// Timeout reports true, as [net.Error] does for a timeout.
func (e *APITimeoutError) Timeout() bool { return true }

// The errors for particular statuses. Each also matches *APIStatusError.
type (
	// BadRequestError is a 400 response.
	BadRequestError struct{ *APIStatusError }
	// AuthenticationError is a 401 response.
	AuthenticationError struct{ *APIStatusError }
	// PermissionDeniedError is a 403 response.
	PermissionDeniedError struct{ *APIStatusError }
	// NotFoundError is a 404 response.
	NotFoundError struct{ *APIStatusError }
	// ConflictError is a 409 response.
	ConflictError struct{ *APIStatusError }
	// UnprocessableEntityError is a 422 response.
	UnprocessableEntityError struct{ *APIStatusError }
	// RateLimitError is a 429 response.
	RateLimitError struct{ *APIStatusError }
	// InternalServerError is a response of 500 or above.
	InternalServerError struct{ *APIStatusError }
)

func (e *BadRequestError) Unwrap() error          { return e.APIStatusError }
func (e *AuthenticationError) Unwrap() error      { return e.APIStatusError }
func (e *PermissionDeniedError) Unwrap() error    { return e.APIStatusError }
func (e *NotFoundError) Unwrap() error            { return e.APIStatusError }
func (e *ConflictError) Unwrap() error            { return e.APIStatusError }
func (e *UnprocessableEntityError) Unwrap() error { return e.APIStatusError }
func (e *RateLimitError) Unwrap() error           { return e.APIStatusError }
func (e *InternalServerError) Unwrap() error      { return e.APIStatusError }

func unwrapWith(base, cause error) []error {
	if cause == nil {
		return []error{base}
	}
	return []error{base, cause}
}

func newError(format string, args ...any) *IsaacusError {
	return &IsaacusError{Message: fmt.Sprintf(format, args...)}
}

func newAPIError(message string, req *http.Request, body any) *APIError {
	return &APIError{IsaacusError: &IsaacusError{Message: message}, Request: req, Body: body}
}

func newValidationError(resp *http.Response, body any, message string, cause error) error {
	return &APIResponseValidationError{
		APIError:   newAPIError(message, resp.Request, body),
		Response:   resp,
		StatusCode: resp.StatusCode,
		Cause:      cause,
	}
}

func newStatusError(resp *http.Response, raw []byte) error {
	text := strings.TrimSpace(string(raw))
	message := text
	var body any = text
	var decoded any
	if json.Unmarshal([]byte(text), &decoded) == nil {
		body = decoded
		message = fmt.Sprintf("Error code: %d - %s", resp.StatusCode, text)
	} else if text == "" {
		message = fmt.Sprintf("Error code: %d", resp.StatusCode)
	}

	base := &APIStatusError{
		APIError:   newAPIError(message, resp.Request, body),
		Response:   resp,
		StatusCode: resp.StatusCode,
	}
	switch code := resp.StatusCode; {
	case code == 400:
		return &BadRequestError{base}
	case code == 401:
		return &AuthenticationError{base}
	case code == 403:
		return &PermissionDeniedError{base}
	case code == 404:
		return &NotFoundError{base}
	case code == 409:
		return &ConflictError{base}
	case code == 422:
		return &UnprocessableEntityError{base}
	case code == 429:
		return &RateLimitError{base}
	case code >= 500:
		return &InternalServerError{base}
	}
	return base
}
