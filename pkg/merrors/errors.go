package merrors

import (
	"errors"
	"net/http"
)

var (
	ErrNotFound            = errors.New("resource not found")
	ErrUserNotFound        = errors.New("user not found")
	ErrTokenExpired        = errors.New("token has expired")
	ErrInvalidEmail        = errors.New("invalid email format")
	ErrInvalidPassword     = errors.New("password must be at least 6 characters long")
	ErrInvalidName         = errors.New("invalid or non-existent name")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrDuplicateEmail      = errors.New("email already exists")
)

func ToHTTPStatus(err error) int {
	switch err {
	case ErrNotFound, ErrUserNotFound:
		return http.StatusNotFound
	case ErrInvalidPassword, ErrInvalidEmail, ErrInvalidCredentials, ErrDuplicateEmail, ErrInvalidName, ErrInvalidRefreshToken:
		return http.StatusBadRequest
	case ErrTokenExpired:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}
