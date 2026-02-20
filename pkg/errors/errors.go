package errors

import "errors"

var (
	ErrDuplicate  = errors.New("duplicate request")
	ErrMissingKey = errors.New("missing idempotency key")
)
