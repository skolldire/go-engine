package concurrency

import (
	"errors"
	"fmt"
	"runtime"
)

var (
	// ErrInvalidConfig identifies invalid concurrency configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid concurrency configuration")
	// ErrClosed identifies pool admission is closed. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrClosed = errors.New("pool admission is closed")
	// ErrSaturated identifies pool capacity unavailable. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrSaturated = errors.New("pool capacity unavailable")
	// ErrAdmissionTimeout identifies pool admission timed out. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrAdmissionTimeout = errors.New("pool admission timed out")
	// ErrDuplicateID identifies job ID is already active. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrDuplicateID = errors.New("job ID is already active")
	// ErrJobTooLarge identifies job weight exceeds capacity. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrJobTooLarge = errors.New("job weight exceeds capacity")
	// ErrKeyAborted identifies pending job canceled after key failure. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrKeyAborted = errors.New("pending job canceled after key failure")
	// ErrPanic identifies task panicked. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrPanic = errors.New("task panicked")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string {
	return fmt.Sprintf("%s: %s: %s", ErrInvalidConfig, e.Field, e.Reason)
}

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error     { return ErrInvalidConfig }
func invalid(field, reason string) error { return &ConfigError{Field: field, Reason: reason} }

// PanicError retains a private panic value, stack and Goexit marker. Error returns only the fixed sentinel text.
type PanicError struct {
	// Value holds the caller value; PanicError values are private diagnostics.
	Value any
	// Stack contains the captured goroutine stack and must not be published.
	Stack []byte
}

// Error returns the error description without adding caller payloads.
func (e *PanicError) Error() string { return ErrPanic.Error() }

// Is reports whether target matches the local sentinel, for errors.Is traversal.
func (e *PanicError) Is(target error) bool { return target == ErrPanic }
func panicError(value any) *PanicError {
	stack := make([]byte, 64<<10)
	n := runtime.Stack(stack, false)
	return &PanicError{Value: value, Stack: stack[:n:n]}
}
