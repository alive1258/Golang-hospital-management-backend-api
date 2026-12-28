package errors

import "net/http"

type AppError struct {
	Code    string
	Message string
	Status  int
}

func (e *AppError) Error() string { return e.Message }

func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, Status: status}
}

var (
	ErrNotFound        = New("NOT_FOUND", "Resource not found", http.StatusNotFound)
	ErrConflict        = New("CONFLICT", "Resource already exists", http.StatusConflict)
	ErrUnauthorized    = New("UNAUTHORIZED", "Unauthorized", http.StatusUnauthorized)
	ErrForbidden       = New("FORBIDDEN", "Forbidden", http.StatusForbidden)
	ErrValidation      = New("VALIDATION_ERROR", "Validation failed", http.StatusUnprocessableEntity)
	ErrBadRequest      = New("BAD_REQUEST", "Bad request", http.StatusBadRequest)
	ErrInternal        = New("INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
)