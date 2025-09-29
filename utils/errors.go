package utils

import "errors"

var (
	// ErrRecordNotFound is returned when a record is not found in the database
	ErrRecordNotFound = errors.New("record not found")

	// ErrForeignKeyViolation is returned when a delete operation would violate foreign key constraints
	ErrForeignKeyViolation = errors.New("foreign key violation")
)
