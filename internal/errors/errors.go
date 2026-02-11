package errors

import (
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/api/googleapi"
)

// Exit codes for the CLI.
const (
	ExitOK             = 0
	ExitGeneral        = 1
	ExitAuth           = 2
	ExitNotFound       = 3
	ExitPermission     = 4
	ExitQuota          = 5
	ExitInvalidInput   = 6
	ExitNetwork        = 7
	ExitConfig         = 8
	ExitNotConfigured  = 9
)

// GacError is the standard error type for gac.
type GacError struct {
	Message  string
	Err      error
	ExitCode int
	Hint     string
}

func (e *GacError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *GacError) Unwrap() error {
	return e.Err
}

// New creates a new GacError.
func New(msg string, exitCode int) *GacError {
	return &GacError{Message: msg, ExitCode: exitCode}
}

// Wrap wraps an existing error into a GacError.
func Wrap(msg string, err error, exitCode int) *GacError {
	return &GacError{Message: msg, Err: err, ExitCode: exitCode}
}

// WithHint adds a user-facing hint to the error.
func (e *GacError) WithHint(hint string) *GacError {
	e.Hint = hint
	return e
}

// FromGoogleAPIError converts a Google API error into a GacError.
func FromGoogleAPIError(err error) *GacError {
	if err == nil {
		return nil
	}

	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case http.StatusUnauthorized:
			return &GacError{
				Message:  "Authentication required",
				Err:      err,
				ExitCode: ExitAuth,
				Hint:     "Run 'gac auth login' to authenticate.",
			}
		case http.StatusForbidden:
			return &GacError{
				Message:  "Permission denied",
				Err:      err,
				ExitCode: ExitPermission,
				Hint:     "Check that your account has access to this resource.",
			}
		case http.StatusNotFound:
			return &GacError{
				Message:  "Resource not found",
				Err:      err,
				ExitCode: ExitNotFound,
			}
		case http.StatusTooManyRequests:
			return &GacError{
				Message:  "API quota exceeded",
				Err:      err,
				ExitCode: ExitQuota,
				Hint:     "Wait a moment and try again, or check your GA4 API quota.",
			}
		default:
			return &GacError{
				Message:  fmt.Sprintf("Google API error (HTTP %d)", apiErr.Code),
				Err:      err,
				ExitCode: ExitGeneral,
			}
		}
	}

	return &GacError{
		Message:  "API request failed",
		Err:      err,
		ExitCode: ExitNetwork,
	}
}

// ExitCodeFrom extracts the exit code from an error.
func ExitCodeFrom(err error) int {
	var gacErr *GacError
	if errors.As(err, &gacErr) {
		return gacErr.ExitCode
	}
	return ExitGeneral
}

// HintFrom extracts the hint from an error, if any.
func HintFrom(err error) string {
	var gacErr *GacError
	if errors.As(err, &gacErr) {
		return gacErr.Hint
	}
	return ""
}
