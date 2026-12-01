package errors

import (
	"context"
	stderrors "errors"
)

var (
	// ErrInvalidConfig identifies invalid config. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = stderrors.New("invalid router error configuration")
	// ErrInvalidCall identifies invalid call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = stderrors.New("invalid router error call")
	// ErrNilContext identifies nil context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = stderrors.New("router/errors: nil context")
	// ErrInvalidProblem identifies invalid problem. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidProblem = stderrors.New("router/errors: invalid classified problem")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "router/errors: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// IncludeRequestID enables the optional accessor without generating an identifier.
	IncludeRequestID bool `mapstructure:"include_request_id" json:"include_request_id"`
	// MaxDetailsBytes bounds public detail UTF-8 bytes before JSON escaping; oversized detail is omitted.
	MaxDetailsBytes int `mapstructure:"max_details_bytes" json:"max_details_bytes"`
}

// Problem contains caller-approved public status, code, title and details; it is not an internal error container.
type Problem struct {
	// Status records status in this independent result snapshot.
	Status int
	// Code is the caller-approved public machine-readable code.
	Code string
	// Title is the caller-approved public title.
	Title string
	// Details contains optional caller-approved public detail, never an automatic error string.
	Details string
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Classify is the explicit caller classification function; shared callbacks must be concurrency-safe.
	Classify func(error) Problem
	// RequestID supplies request id for Dependencies; the enclosing type defines validation and ownership.
	RequestID func(context.Context) string
}

// Responder writes caller-classified public errors. It is immutable and reusable with independent writers and concurrency-safe callbacks.
type Responder struct {
	cfg  Config
	deps Dependencies
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{IncludeRequestID: true, MaxDetailsBytes: 4096} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	if cfg.MaxDetailsBytes <= 0 {
		return &ConfigError{Field: "MaxDetailsBytes", Reason: "must be positive"}
	}
	return nil
}

// NewResponder validates and captures configuration and borrowed callbacks without classifying errors or writing a response.
func NewResponder(cfg Config, deps Dependencies) (*Responder, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Classify == nil {
		return nil, &ConfigError{Field: "Classify", Reason: "is required"}
	}
	return &Responder{cfg: cfg, deps: deps}, nil
}
