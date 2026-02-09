package errors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// AppError represents a domain-specific error with HTTP mapping
type AppError struct {
	Code       string // machine readable code (INSUFFICIENT_FUNDS) etc
	Message    string // human readable message
	StatusCode int    // http status code
	Err        error  // underlying error for logging
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// HTTPError writes the error as a json response
func (e *AppError) HTTPError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.StatusCode)

	response := map[string]interface{}{
		"error": map[string]string{
			"code":    e.Code,
			"message": e.Message,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// Prwdefined error constructors
func NewValidationError(msg string) *AppError {
	return &AppError{
		Code:       "VALIDATION_ERROR",
		Message:    msg,
		StatusCode: http.StatusUnprocessableEntity,
	}
}

func NewBadRequestError(msg string) *AppError {
	return &AppError{
		Code: "BAD_REQUEST",
		Message: msg,
		StatusCode: http.StatusBadRequest,
	}
}

func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Code:       "NOT_FOUND",
		Message:    fmt.Sprintf("%s not found", resource),
		StatusCode: http.StatusNotFound,
	}
}

func NewUnauthorizedError(msg string) *AppError {
	if msg == "" {
		msg = "UNAUTHORIZED"
	}

	return &AppError{
		Code:       "UNAUTHORIZED",
		Message:    msg,
		StatusCode: http.StatusUnauthorized,
	}
}

func NewForbiddenError(msg string) *AppError {
	return &AppError{
		Code:       "FORBIDDEN",
		Message:    msg,
		StatusCode: http.StatusForbidden,
	}
}

func NewConflictError(msg string) *AppError {
	return &AppError{
		Code:       "CONFLICT",
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

func NewInternalError(msg string) *AppError {
	return &AppError{
		Code:       "SERVER_ERROR",
		Message:    msg,
		StatusCode: http.StatusInternalServerError,
	}
}

// Domain specific errors
func ErrInsufficientFunds() *AppError {
	return &AppError{
		Code:       "INSUFFICIENT_FUNDS",
		Message:    "Insufficient credits for this request",
		StatusCode: http.StatusPaymentRequired, // 402
	}
}

func ErrRateLimitExceeded() *AppError {
	return &AppError{
		Code:       "RATE_LIMIT_EXCEEDED",
		Message:    "Rate limit exceeded. Please slow down.",
		StatusCode: http.StatusTooManyRequests, // 429
	}
}

func ErrInvalidAPIKey() *AppError {
	return &AppError{
		Code:       "INVALID_API_KEY",
		Message:    "Invalid or revoked API key",
		StatusCode: http.StatusUnauthorized,
	}
}

func ErrProxyInactive() *AppError {
	return &AppError{
		Code:       "PROXY_INACTIVE",
		Message:    "This proxy endpoint is currently inactive",
		StatusCode: http.StatusServiceUnavailable,
	}
}

// Helper to check error type
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError

	if errors.As(err, &appErr) {
		return appErr, true
	}

	return nil, false
}

// Wrap standard errors
func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
