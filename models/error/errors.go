package error

import "errors"

var (
	ErrEventNameRequired = errors.New("event name is required")
	ErrTimestampInFuture = errors.New("timestamp cannot be in the future")
	ErrTimestampTooOld   = errors.New("timestamp is too far in the past")
	ErrTooManyProperties = errors.New("properties must contain no more than 100 fields")
	ErrEventNotFound     = errors.New("event not found")
	ErrNoDocuments       = errors.New("resource not found")
	ErrProjectNotFound   = errors.New("project not found")
	ErrInvalidProjectID  = errors.New("invalid project ID format")
)
