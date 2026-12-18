// Package utils holds small helpers shared by all layers.
package utils

import (
	"errors"
	"net/http"
)

// AppError is the single error type that crosses layer boundaries; the error handler renders it.
type AppError struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

func (e *AppError) Error() string { return e.Message }

func NewError(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

func BadRequest(msg string) *AppError { return NewError(http.StatusBadRequest, "BAD_REQUEST", msg) }
func Unauthorized(msg string) *AppError {
	return NewError(http.StatusUnauthorized, "UNAUTHORIZED", msg)
}
func Forbidden(msg string) *AppError { return NewError(http.StatusForbidden, "FORBIDDEN", msg) }
func NotFound(what string) *AppError {
	return NewError(http.StatusNotFound, "NOT_FOUND", what+" not found")
}
func Conflict(msg string) *AppError { return NewError(http.StatusConflict, "CONFLICT", msg) }

func Validation(details map[string]string) *AppError {
	return &AppError{Status: http.StatusUnprocessableEntity, Code: "VALIDATION_ERROR",
		Message: "Validation failed", Details: details}
}

// AsAppError converts any error to an *AppError (unknown errors become 500 without leaking internals).
func AsAppError(err error) *AppError {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return NewError(http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong")
}
