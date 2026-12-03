package otel

import (
	"context"
	"maps"

	api "go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// MessagePropagation carries tracing context across transports and durable queues.
type MessagePropagation struct {
	Propagator propagation.TextMapPropagator
}

func (p MessagePropagation) propagator() propagation.TextMapPropagator {
	if p.Propagator != nil {
		return p.Propagator
	}
	return api.GetTextMapPropagator()
}

// Inject returns a copy of headers with the configured trace context.
func (p MessagePropagation) Inject(ctx context.Context, headers map[string]string) map[string]string {
	carrier := make(propagation.MapCarrier, len(headers))
	maps.Copy(carrier, headers)
	p.propagator().Inject(ctx, carrier)
	return carrier
}

// Extract restores a remote context while retaining the caller's cancellation.
func (p MessagePropagation) Extract(ctx context.Context, headers map[string]string) context.Context {
	return p.propagator().Extract(ctx, propagation.MapCarrier(headers))
}

// InjectAMQP preserves non-string RabbitMQ headers.
func (p MessagePropagation) InjectAMQP(ctx context.Context, headers map[string]any) map[string]any {
	carrier := make(map[string]any, len(headers))
	maps.Copy(carrier, headers)
	for key, value := range p.Inject(ctx, nil) {
		carrier[key] = value
	}
	return carrier
}

// ExtractAMQP reads RabbitMQ string headers as propagation fields.
func (p MessagePropagation) ExtractAMQP(ctx context.Context, headers map[string]any) context.Context {
	carrier := make(map[string]string)
	for key, value := range headers {
		if text, ok := value.(string); ok {
			carrier[key] = text
		}
	}
	return p.Extract(ctx, carrier)
}
