package apperr

import (
	"errors"
	"net/http"
)

var (
	// Auth
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyTaken  = errors.New("email already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrValidation         = errors.New("validation error")

	// Training
	ErrSessionNotFound      = errors.New("session not found")
	ErrPartnerNotFound      = errors.New("partner not found")
	ErrPartnerAlreadyExists = errors.New("partner already exists")

	// Gameplan
	ErrGameplanNotFound  = errors.New("gameplan not found")
	ErrNodeNotFound      = errors.New("node not found")
	ErrTechniqueNotFound = errors.New("technique not found")
)

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string { return e.Err.Error() }
func (e *AppError) Unwrap() error { return e.Err }

func New(code int, message string, sentinel error) *AppError {
	return &AppError{Code: code, Message: message, Err: sentinel}
}

func HTTPStatus(err error) int {
	switch {
	case errors.Is(err, ErrUserNotFound),
		errors.Is(err, ErrSessionNotFound),
		errors.Is(err, ErrPartnerNotFound),
		errors.Is(err, ErrGameplanNotFound),
		errors.Is(err, ErrNodeNotFound),
		errors.Is(err, ErrTechniqueNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrEmailAlreadyTaken),
		errors.Is(err, ErrPartnerAlreadyExists):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidCredentials),
		errors.Is(err, ErrInvalidToken):
		return http.StatusUnauthorized
	case errors.Is(err, ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, ErrValidation):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
