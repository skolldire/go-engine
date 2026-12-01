package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
)

// ErrInvalidConfig identifies invalid logging configuration. Match it with errors.Is; returned errors may wrap additional private causes.
var ErrInvalidConfig = errors.New("invalid logging configuration")

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason contains a fixed validation or public health reason without supplied secret values.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return fmt.Sprintf("logging: %s: %s", e.Field, e.Reason) }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Level selects a fixed documented log level without normalization.
	Level string `mapstructure:"level" json:"level"`
	// Format selects the documented output format.
	Format string `mapstructure:"format" json:"format"`
	// AddSource supplies add source for Config; the enclosing type defines validation and ownership.
	AddSource bool `mapstructure:"add_source" json:"add_source"`
	// RedactKeys lists exact case-insensitive sensitive keys; nil disables only configured-key selection.
	RedactKeys []string `mapstructure:"redact_keys" json:"redact_keys"`
	// MaxValueBytes bounds normalized text leaves, not total record memory; redacted markers are never partially truncated.
	MaxValueBytes int `mapstructure:"max_value_bytes" json:"max_value_bytes"`
}

// Redactor transforms non-group user attributes before mandatory protection. Shared callbacks must be concurrency-safe; their panics propagate.
type Redactor func(groups []string, attr slog.Attr) slog.Attr

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Output is the borrowed writer; the module never closes it.
	Output io.Writer
	// Attrs contains static user attributes materialized at construction.
	Attrs []slog.Attr
	// Redactor is the optional borrowed concurrency-safe attribute callback.
	Redactor Redactor
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config {
	return Config{Level: "info", Format: "json", RedactKeys: []string{"password", "token", "authorization", "secret"}, MaxValueBytes: 4096}
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	switch cfg.Level {
	case "debug", "info", "warn", "error":
	default:
		return &ConfigError{Field: "Level", Reason: "must be debug, info, warn or error"}
	}
	switch cfg.Format {
	case "json", "text":
	default:
		return &ConfigError{Field: "Format", Reason: "must be json or text"}
	}
	for i, key := range cfg.RedactKeys {
		if key == "" {
			return &ConfigError{Field: fmt.Sprintf("RedactKeys[%d]", i), Reason: "must not be empty"}
		}
	}
	if cfg.MaxValueBytes <= 0 {
		return &ConfigError{Field: "MaxValueBytes", Reason: "must be positive"}
	}
	return nil
}

// New validates configuration and constructs a slog logger with the borrowed writer, materialized static attributes and shared derived-handler synchronization. It never closes Output.
func New(cfg Config, deps Dependencies) (*slog.Logger, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Output == nil {
		return nil, &ConfigError{Field: "Output", Reason: "writer is required"}
	}
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	options := &slog.HandlerOptions{Level: level, AddSource: cfg.AddSource}
	var output slog.Handler
	if cfg.Format == "json" {
		output = slog.NewJSONHandler(deps.Output, options)
	} else {
		output = slog.NewTextHandler(deps.Output, options)
	}
	h := &handler{output: output, policy: &policy{keys: slices.Clone(cfg.RedactKeys), maxBytes: cfg.MaxValueBytes, redactor: deps.Redactor}}
	var selected slog.Handler = h
	if len(deps.Attrs) > 0 {
		selected = h.WithAttrs(slices.Clone(deps.Attrs))
	}
	return slog.New(selected), nil
}
