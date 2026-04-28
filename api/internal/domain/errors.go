package domain

import "errors"

var (
	ErrInvalidUser = errors.New("invalid user data")
	ErrNotFound    = errors.New("record not found")
)
