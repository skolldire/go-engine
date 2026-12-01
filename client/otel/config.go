package otel

import (
	"errors"
	"reflect"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// ErrInvalidConfig identifies invalid client telemetry configuration. Match it with errors.Is; returned errors may wrap additional private causes.
var ErrInvalidConfig = errors.New("invalid client telemetry configuration")

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "client/otel: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// InstrumentationName is the required API instrumentation scope name.
	InstrumentationName string `mapstructure:"instrumentation_name" json:"instrumentation_name"`
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// TracerProvider is the optional borrowed API trace provider, never a global fallback.
	TracerProvider trace.TracerProvider
	// MeterProvider is the optional borrowed API metric provider, never a global fallback.
	MeterProvider metric.MeterProvider
	// IsFailure optionally classifies non-nil operation errors for trace status, without publishing error text.
	IsFailure func(error) bool
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	if cfg.InstrumentationName == "" {
		return &ConfigError{Field: "InstrumentationName", Reason: "is required"}
	}
	return nil
}
func nilPointer(value any) bool {
	return value != nil && reflect.ValueOf(value).Kind() == reflect.Pointer && reflect.ValueOf(value).IsNil()
}
func validate(cfg Config, deps Dependencies) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if nilPointer(deps.TracerProvider) {
		return &ConfigError{Field: "TracerProvider", Reason: "must not be a nil pointer"}
	}
	if nilPointer(deps.MeterProvider) {
		return &ConfigError{Field: "MeterProvider", Reason: "must not be a nil pointer"}
	}
	if deps.TracerProvider == nil && deps.MeterProvider == nil {
		return &ConfigError{Field: "Dependencies", Reason: "at least one provider is required"}
	}
	if deps.IsFailure != nil && deps.TracerProvider == nil {
		return &ConfigError{Field: "IsFailure", Reason: "requires TracerProvider"}
	}
	return nil
}
