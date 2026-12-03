package router

import "errors"

var (
	// ErrInvalidConfig identifies invalid router configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid router configuration")
	// ErrInvalidCall identifies invalid router call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = errors.New("invalid router call")
	// ErrFrozen identifies router is frozen. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrFrozen = errors.New("router is frozen")
	// ErrDuplicateRoute identifies duplicate route. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrDuplicateRoute = errors.New("duplicate route")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "router: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }
