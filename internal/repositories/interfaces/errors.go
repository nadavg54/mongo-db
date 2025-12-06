package interfaces

import "errors"

var (
	// ErrNotFound is returned when a record is not found
	ErrNotFound = errors.New("record not found")

	// ErrDuplicateKey is returned when a unique constraint is violated
	ErrDuplicateKey = errors.New("duplicate key violation")

	// ErrUnsupportedDatabase is returned when an unsupported database type is specified
	ErrUnsupportedDatabase = errors.New("unsupported database type")
)

