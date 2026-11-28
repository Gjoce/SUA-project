package service

import "errors"

var (
	ErrForbidden = errors.New("access forbidden")
	ErrInvalid   = errors.New("invalid request")
	ErrNotFound  = errors.New("resource not found")
	ErrConflict  = errors.New("state conflict")
)
