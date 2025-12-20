package utils

import "net/http"

type AppError struct {
	Code       string
	Message    string
	Status     bool
	HTTPStatus int
}

func (e *AppError) Error() string {
	return e.Message
}

var (
	ErrOrgEmailExists = &AppError{
		Code:       "ORGANIZATION_EMAIL_ALREADY_EXISTS",
		Message:    "An organization with this email already exists.",
		HTTPStatus: http.StatusConflict,
		Status:     false,
	}

	ErrOrgSchemaExists = &AppError{
		Code:       "ORGANIZATION_SCHEMA_ALREADY_EXISTS",
		Message:    "An organization with this schema already exists.",
		HTTPStatus: http.StatusConflict,
		Status:     false,
	}

	ErrOrgNotFound = &AppError{
		Code:       "ORGANIZATION_NOT_FOUND",
		Message:    "The requested organization was not found.",
		HTTPStatus: http.StatusNotFound,
		Status:     false,
	}
)
