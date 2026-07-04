// Package service содержит бизнес-логику приложения: аутентификацию,
// управление командами и задачами, проверки прав доступа.
package service

import "errors"

var (
	ErrValidation      = errors.New("validation error")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrInvalidPassword = errors.New("invalid email or password")
)
