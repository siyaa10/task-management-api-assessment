package apperr

import "errors"

var (
	ErrNotFound     = errors.New("task not found")
	ErrDuplicate    = errors.New("task already exists")
	ErrInvalidInput = errors.New("invalid input")
)
