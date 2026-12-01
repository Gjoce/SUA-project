package service

import "errors"

var (
	ErrConflict = errors.New("state conflict")
)
