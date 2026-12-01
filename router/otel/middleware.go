package otel

import (
	"errors"
	"reflect"
	"strings"

	"github.com/skolldire/go-engine/router"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// ErrInvalidConfig identifies an invalid middleware configuration.
var ErrInvalidConfig = errors.New("invalid HTTP telemetry configuration")

// ConfigError identifies a rejected field without embedding its input.
type ConfigError struct {
	Field  string
	Reason string
}

func (e *ConfigError) Error() string { return "router/otel: " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config describes the operation recorded for incoming requests.
type Config struct {
	Operation string `json:"operation" mapstructure:"operation"`
}

// DefaultConfig provides a stable name shared across HTTP requests.
func DefaultConfig() Config { return Config{Operation: "HTTP"} }

// Validate rejects empty names.
func (cfg Config) Validate() error {
	if strings.TrimSpace(cfg.Operation) == "" {
		return &ConfigError{Field: "Operation", Reason: "is required"}
	}
	return nil
}

// Dependencies supplies borrowed providers and an explicit propagation policy.
type Dependencies struct {
	TracerProvider trace.TracerProvider
	MeterProvider  metric.MeterProvider
	Propagator     propagation.TextMapPropagator
}

// New returns a decorator compatible with router.Mux.Use.
func New(cfg Config, deps Dependencies) (router.Middleware, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	for _, dep := range []struct {
		field string
		value any
	}{
		{"TracerProvider", deps.TracerProvider},
		{"MeterProvider", deps.MeterProvider},
		{"Propagator", deps.Propagator},
	} {
		if missing(dep.value) {
			return nil, &ConfigError{Field: dep.field, Reason: "is required"}
		}
	}
	return otelhttp.NewMiddleware(cfg.Operation,
		otelhttp.WithTracerProvider(deps.TracerProvider),
		otelhttp.WithMeterProvider(deps.MeterProvider),
		otelhttp.WithPropagators(deps.Propagator)), nil
}

func missing(value any) bool {
	switch v := reflect.ValueOf(value); v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Interface, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
