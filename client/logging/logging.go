package logging

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/skolldire/go-engine/client"
)

// ErrInvalidConfig identifies invalid client logging configuration. Match it with errors.Is; returned errors may wrap additional private causes.
var ErrInvalidConfig = errors.New("invalid client logging configuration")

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason contains a fixed validation or public health reason without supplied secret values.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "client/logging: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Level selects a fixed documented log level without normalization.
	Level string `mapstructure:"level" json:"level"`
	// IncludeDuration enables duration measurement; false avoids reading the clock.
	IncludeDuration bool `mapstructure:"include_duration" json:"include_duration"`
}

// Logger is the minimal consumer-side logging interface satisfied by slog.Logger; shared implementations must support concurrent calls.
type Logger interface {
	// Enabled reports whether a call should be observed at the fixed level.
	Enabled(context.Context, slog.Level) bool
	// LogAttrs emits the completion attempt synchronously; callback panics propagate.
	LogAttrs(context.Context, slog.Level, string, ...slog.Attr)
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Logger is the borrowed logger; shared implementations must be concurrency-safe and the module never closes it.
	Logger Logger
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{Level: "debug", IncludeDuration: true} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	if cfg.Level != "debug" && cfg.Level != "info" {
		return &ConfigError{Field: "Level", Reason: "must be debug or info"}
	}
	return nil
}

// New validates explicit configuration and constructs an independent instance. See Dependencies and the module README for transferred versus borrowed resources; caller-specific fields are not defaulted.
func New[T any](cfg Config, deps Dependencies) (client.Middleware[T], error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Logger == nil {
		return nil, &ConfigError{Field: "Logger", Reason: "logger is required"}
	}
	if logger, ok := deps.Logger.(*slog.Logger); ok && logger == nil {
		return nil, &ConfigError{Field: "Logger", Reason: "logger is required"}
	}
	level := slog.LevelDebug
	if cfg.Level == "info" {
		level = slog.LevelInfo
	}
	return middleware[T](level, cfg.IncludeDuration, deps.Logger, time.Now), nil
}
func middleware[T any](level slog.Level, includeDuration bool, logger Logger, now func() time.Time) client.Middleware[T] {
	return func(next client.Handler[T]) client.Handler[T] {
		if next == nil {
			return nil
		}
		return func(ctx context.Context, info client.Invocation, operation client.Operation[T]) (T, error) {
			if !logger.Enabled(ctx, level) {
				return next(ctx, info, operation)
			}
			var start time.Time
			if includeDuration {
				start = now()
			}
			result, err := next(ctx, info, operation)
			attrs := [4]slog.Attr{
				slog.String("component", info.Component),
				slog.String("operation", info.Operation),
				slog.Bool("success", err == nil),
			}
			count := 3
			if includeDuration {
				attrs[3] = slog.Duration("duration", now().Sub(start))
				count++
			}
			logger.LogAttrs(ctx, level, "operation completed", attrs[:count]...)
			return result, err
		}
	}
}
