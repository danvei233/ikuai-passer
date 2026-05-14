package support

import (
	"errors"
	"net/http"
)

type AppError struct {
	Status  int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewError(status int, message, detail string) *AppError {
	return &AppError{
		Status:  status,
		Message: message,
		Detail:  detail,
	}
}

func BadRequest(message, detail string) *AppError {
	return NewError(http.StatusBadRequest, message, detail)
}

func Unauthorized(message string) *AppError {
	return NewError(http.StatusUnauthorized, message, "")
}

func Forbidden(message string) *AppError {
	return NewError(http.StatusForbidden, message, "")
}

func NotFound(message string) *AppError {
	return NewError(http.StatusNotFound, message, "")
}

func Conflict(message, detail string) *AppError {
	return NewError(http.StatusConflict, message, detail)
}

func TooManyRequests(message, detail string) *AppError {
	return NewError(http.StatusTooManyRequests, message, detail)
}

func Internal(message string, err error) *AppError {
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	return NewError(http.StatusInternalServerError, message, detail)
}

func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
