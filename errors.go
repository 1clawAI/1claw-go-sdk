package oneclaw

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/1clawAI/1claw-go-sdk/internal/openapi"
)

// Common SDK errors. Use errors.Is to check.
var (
	ErrUnauthorized   = errors.New("1claw: unauthorized")
	ErrValidation     = errors.New("1claw: validation error")
	ErrNotFound       = errors.New("1claw: not found")
	ErrRateLimited    = errors.New("1claw: rate limited")
	ErrPaymentRequired = errors.New("1claw: payment required")
	ErrServerError    = errors.New("1claw: server error")
)

// AuthError represents an authentication or authorization failure.
type AuthError struct {
	StatusCode int
	Message    string
	Detail     string
	Body       []byte
}

func (e *AuthError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s (%s)", ErrUnauthorized, e.Message, e.Detail)
	}
	return fmt.Sprintf("%s: %s", ErrUnauthorized, e.Message)
}

func (e *AuthError) Is(target error) bool {
	return target == ErrUnauthorized
}

// APIError wraps API response errors with status and body.
type APIError struct {
	StatusCode int
	Message    string
	Detail     string
	Body       []byte
}

func (e *APIError) Error() string {
	msg := e.Message
	if e.Detail != "" {
		msg += ": " + e.Detail
	}
	return fmt.Sprintf("1claw API error (status %d): %s", e.StatusCode, msg)
}

// Is reports whether target is the sentinel error for this status code.
func (e *APIError) Is(target error) bool {
	switch e.StatusCode {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return target == ErrValidation
	case http.StatusUnauthorized, http.StatusForbidden:
		return target == ErrUnauthorized
	case http.StatusPaymentRequired:
		return target == ErrPaymentRequired
	case http.StatusNotFound:
		return target == ErrNotFound
	case http.StatusTooManyRequests:
		return target == ErrRateLimited
	}
	return e.StatusCode >= http.StatusInternalServerError && target == ErrServerError
}

// newAPIError reads a problem-details body. Any other body is kept as the detail.
func newAPIError(status int, body []byte) *APIError {
	var pd struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(body, &pd)
	e := &APIError{StatusCode: status, Message: pd.Title, Detail: pd.Detail, Body: body}
	if pd.Title == "" && pd.Detail == "" {
		e.Detail = string(body)
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	return e
}

// wrapAPIError converts openapi errors to SDK errors. resp is the response the call returned, if any.
func wrapAPIError(err error, resp *http.Response) error {
	if err == nil {
		return nil
	}
	if gerr, ok := err.(*openapi.GenericOpenAPIError); ok {
		// The status comes from resp: a body that does not match the spec leaves only the decode error in err.
		if resp != nil && resp.StatusCode >= http.StatusMultipleChoices {
			return newAPIError(resp.StatusCode, gerr.Body())
		}
		return &APIError{
			Message: gerr.Error(),
			Body:    gerr.Body(),
		}
	}
	return err
}
