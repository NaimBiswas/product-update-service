package errors

import "errors"

// Common application errors
var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrQueueFull       = errors.New("queue is full")
)