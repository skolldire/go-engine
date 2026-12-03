// Package otlphttp constructs OTLP HTTP exporters for explicitly composed telemetry.
package otlphttp

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"strings"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// ErrInvalidConfig identifies a rejected exporter configuration.
var ErrInvalidConfig = errors.New("invalid OTLP exporter configuration")

// ConfigError identifies a rejected field without embedding its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "otlphttp: " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config sets the collector endpoint, timeout and optional per-request headers.
type Config struct {
	Endpoint string            `json:"endpoint" mapstructure:"endpoint"`
	Timeout  time.Duration     `json:"timeout" mapstructure:"timeout"`
	Headers  map[string]string `json:"headers" mapstructure:"headers"`
}

// DefaultConfig selects a TLS endpoint and bounds each export.
func DefaultConfig() Config {
	return Config{Endpoint: "https://localhost:4318", Timeout: 10 * time.Second}
}

// Validate checks the literal options without supplying defaults.
func (c Config) Validate() error {
	_, err := c.endpoint()
	return err
}

func (c Config) endpoint() (*url.URL, error) {
	u, err := url.Parse(c.Endpoint)
	switch {
	case err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" ||
		u.ForceQuery || strings.Contains(c.Endpoint, "#") ||
		(u.Scheme != "https" && u.Scheme != "http"):
		return nil, &ConfigError{Field: "Endpoint", Reason: "must be an absolute HTTP or HTTPS collector URL without credentials, query or fragment"}
	case c.Timeout <= 0:
		return nil, &ConfigError{Field: "Timeout", Reason: "must be positive"}
	}
	return u, nil
}

// NewTrace constructs a caller-owned span exporter.
func NewTrace(ctx context.Context, c Config) (sdktrace.SpanExporter, error) {
	if ctx == nil {
		return nil, &ConfigError{Field: "Context", Reason: "is required"}
	}
	u, err := c.endpoint()
	if err != nil {
		return nil, err
	}
	return otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(u.String()),
		otlptracehttp.WithHeaders(copyHeaders(c.Headers)), otlptracehttp.WithTimeout(c.Timeout), otlptracehttp.WithURLPath(signalPath(u, "traces")))
}

// NewMetrics constructs a caller-owned metric exporter.
func NewMetrics(ctx context.Context, c Config) (sdkmetric.Exporter, error) {
	if ctx == nil {
		return nil, &ConfigError{Field: "Context", Reason: "is required"}
	}
	u, err := c.endpoint()
	if err != nil {
		return nil, err
	}
	return otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(u.String()),
		otlpmetrichttp.WithHeaders(copyHeaders(c.Headers)), otlpmetrichttp.WithTimeout(c.Timeout), otlpmetrichttp.WithURLPath(signalPath(u, "metrics")))
}

func copyHeaders(headers map[string]string) map[string]string {
	out := make(map[string]string, len(headers))
	maps.Copy(out, headers)
	return out
}

func signalPath(endpoint *url.URL, signal string) string {
	return strings.TrimRight(endpoint.Path, "/") + "/v1/" + signal
}
