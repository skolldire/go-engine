package otel

import (
	"context"
	"errors"
	"math"
	"sync"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/exemplar"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	// ErrInvalidConfig identifies invalid telemetry configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid telemetry configuration")
	// ErrNilContext identifies telemetry: nil context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = errors.New("telemetry: nil context")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "telemetry/otel: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// ServiceName is the required explicit resource service name.
	ServiceName string `mapstructure:"service_name" json:"service_name"`
	// ServiceVersion optionally sets the explicit resource service version.
	ServiceVersion string `mapstructure:"service_version" json:"service_version"`
	// Environment optionally sets the explicit deployment environment resource attribute.
	Environment string `mapstructure:"environment" json:"environment"`
	// SamplingRatio controls root sampling; parent sampling follows the native ParentBased sampler.
	SamplingRatio float64 `mapstructure:"sampling_ratio" json:"sampling_ratio"`
	// MaxAttributes bounds native trace attribute counts; metrics cardinality is outside this limit.
	MaxAttributes int `mapstructure:"max_attributes" json:"max_attributes"`
	// MaxAttributeValueLength bounds span attribute string length in characters as counted by the SDK; it does not limit event/link text.
	MaxAttributeValueLength int `mapstructure:"max_attribute_value_length" json:"max_attribute_value_length"`
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// TraceProcessor transfers ownership to the provider only after New succeeds.
	TraceProcessor sdktrace.SpanProcessor
	// MetricReader transfers ownership to the provider only after New succeeds.
	MetricReader sdkmetric.Reader
}

// Provider owns injected telemetry lifecycle after successful construction. Do not copy it after New.
type Provider struct {
	tracing *sdktrace.TracerProvider
	metrics *sdkmetric.MeterProvider
	mu      sync.Mutex
	started bool
	done    chan struct{}
	result  error
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config {
	return Config{SamplingRatio: 1, MaxAttributes: 128, MaxAttributeValueLength: 4096}
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	switch {
	case cfg.ServiceName == "":
		return &ConfigError{Field: "ServiceName", Reason: "is required"}
	case math.IsNaN(cfg.SamplingRatio) || math.IsInf(cfg.SamplingRatio, 0) || cfg.SamplingRatio < 0 || cfg.SamplingRatio > 1:
		return &ConfigError{Field: "SamplingRatio", Reason: "must be finite and in [0,1]"}
	case cfg.MaxAttributes <= 0:
		return &ConfigError{Field: "MaxAttributes", Reason: "must be positive"}
	case cfg.MaxAttributeValueLength <= 0:
		return &ConfigError{Field: "MaxAttributeValueLength", Reason: "must be positive"}
	}
	return nil
}

// New validates configuration, constructs native providers and transfers injected processor/reader ownership only on success. It does not install globals or construct exporters.
func New(cfg Config, deps Dependencies) (*Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	attrs := []attribute.KeyValue{semconv.ServiceName(cfg.ServiceName)}
	if cfg.ServiceVersion != "" {
		attrs = append(attrs, semconv.ServiceVersion(cfg.ServiceVersion))
	}
	if cfg.Environment != "" {
		attrs = append(attrs, semconv.DeploymentEnvironmentNameKey.String(cfg.Environment))
	}
	res := resource.NewWithAttributes(semconv.SchemaURL, attrs...)
	traceOptions := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SamplingRatio))),
		sdktrace.WithRawSpanLimits(sdktrace.SpanLimits{
			AttributeValueLengthLimit:   cfg.MaxAttributeValueLength,
			AttributeValueDepthLimit:    sdktrace.DefaultAttributeValueDepthLimit,
			AttributeCountLimit:         cfg.MaxAttributes,
			AttributePerEventCountLimit: cfg.MaxAttributes,
			AttributePerLinkCountLimit:  cfg.MaxAttributes,
			EventCountLimit:             128, LinkCountLimit: 128,
		}),
	}
	if deps.TraceProcessor != nil {
		traceOptions = append(traceOptions, sdktrace.WithSpanProcessor(deps.TraceProcessor))
	}
	metricOptions := []sdkmetric.Option{sdkmetric.WithResource(res), sdkmetric.WithExemplarFilter(exemplar.TraceBasedFilter), sdkmetric.WithCardinalityLimit(0)}
	if deps.MetricReader != nil {
		metricOptions = append(metricOptions, sdkmetric.WithReader(deps.MetricReader))
	}
	return &Provider{tracing: sdktrace.NewTracerProvider(traceOptions...), metrics: sdkmetric.NewMeterProvider(metricOptions...), done: make(chan struct{})}, nil
}

// Tracer returns a native API tracer scoped to name; lifecycle remains owned by the provider.
func (p *Provider) Tracer(name string) trace.Tracer { return p.tracing.Tracer(name) }

// Meter returns a native API meter scoped to name; lifecycle remains owned by the provider.
func (p *Provider) Meter(name string) metric.Meter { return p.metrics.Meter(name) }

// TracerProvider returns the API tracer-provider interface without exposing mutable SDK state.
func (p *Provider) TracerProvider() trace.TracerProvider { return p.tracing }

// MeterProvider returns the API meter-provider interface without exposing mutable SDK state.
func (p *Provider) MeterProvider() metric.MeterProvider { return p.metrics }

// Shutdown invokes both native provider shutdowns once, joining their causes.
// Concurrent and subsequent calls wait for that first result or their own ctx;
// they never retry closure. A nil context returns ErrNilContext. Cancellation
// is cooperative and cannot force a borrowed callback to terminate.
func (p *Provider) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	p.mu.Lock()
	if p.started {
		p.mu.Unlock()
		select {
		case <-p.done:
			return p.result
		default:
		}
		select {
		case <-p.done:
			return p.result
		case <-ctx.Done():
			return errors.Join(ctx.Err(), context.Cause(ctx))
		}
	}
	p.started = true
	p.mu.Unlock()
	return p.close(ctx)
}
func (p *Provider) close(ctx context.Context) (result error) {
	completed := false
	var traceError, metricError error
	defer func() {
		if !completed {
			result = errors.Join(errors.New("telemetry shutdown did not return normally"), traceError, metricError)
		}
		p.mu.Lock()
		p.result = result
		close(p.done)
		p.mu.Unlock()
	}()
	func() { defer func() { metricError = p.metrics.Shutdown(ctx) }(); traceError = p.tracing.Shutdown(ctx) }()
	completed = true
	return errors.Join(traceError, metricError)
}
