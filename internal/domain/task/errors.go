package task

import "errors"

var ErrNotFound = errors.New("task not found")

var ErrInvalidRecurrencePattern = errors.New("invalid recurrence pattern")
