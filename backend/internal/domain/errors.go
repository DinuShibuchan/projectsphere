package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrForbidden    = errors.New("access forbidden")
	ErrUnauthorized = errors.New("unauthorized")
	ErrConflict     = errors.New("resource conflict")
	ErrValidation   = errors.New("validation failed")
	ErrInactive     = errors.New("account or organization is inactive")
)

// AppError wraps a sentinel domain error with a safe user-facing message.
type AppError struct {
	Err     error
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewValidationError(msg string) error {
	return &AppError{Err: ErrValidation, Code: "VALIDATION_ERROR", Message: msg}
}

func NewConflictError(msg string) error {
	return &AppError{Err: ErrConflict, Code: "CONFLICT", Message: msg}
}

func NewNotFoundError(msg string) error {
	return &AppError{Err: ErrNotFound, Code: "NOT_FOUND", Message: msg}
}

func NewForbiddenError(msg string) error {
	return &AppError{Err: ErrForbidden, Code: "FORBIDDEN", Message: msg}
}

func NewUnauthorizedError(msg string) error {
	return &AppError{Err: ErrUnauthorized, Code: "UNAUTHORIZED", Message: msg}
}

func NewInactiveError(msg string) error {
	return &AppError{Err: ErrInactive, Code: "INACTIVE_ACCOUNT", Message: msg}
}
