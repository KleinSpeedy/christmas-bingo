package service

import "fmt"

// ErrorCode categorizes a domain error for translation by the API layer.
type ErrorCode string

const (
	ErrorInternal        ErrorCode = "internal"
	ErrorInvalid         ErrorCode = "invalid"
	ErrorUnauthenticated ErrorCode = "unauthenticated"
	ErrorConflict        ErrorCode = "conflict"
	ErrorNotFound        ErrorCode = "not_found"
	ErrorForbidden       ErrorCode = "forbidden"
)

// ServiceError carries a domain error code and a user-facing message.
type ServiceError struct {
	Code    ErrorCode
	Message string
	Cause   error
}

// Error returns the message and wrapped cause when present.
func (e *ServiceError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap exposes the underlying cause for errors.Is and errors.As.
func (e *ServiceError) Unwrap() error {
	return e.Cause
}

func domainError(code ErrorCode, message string) error {
	return &ServiceError{Code: code, Message: message}
}

func internalError(message, context string, err error) error {
	return &ServiceError{Code: ErrorInternal, Message: message, Cause: fmt.Errorf("%s: %w", context, err)}
}
