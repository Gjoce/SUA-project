package service

import "errors"

var (
	ErrForbidden   = errors.New("access forbidden")
	ErrInvalid     = errors.New("invalid request")
	ErrConflict    = errors.New("state conflict")
	ErrUnavailable = errors.New("inventory compensation failed")
)
