package otel

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestMessagePropagation(t *testing.T) {
	parent := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(t.Context(), parent)
	propagation := MessagePropagation{Propagator: propagation.TraceContext{}}
	headers := map[string]string{"tenant": "example"}
	injected := propagation.Inject(ctx, headers)
	extracted := trace.SpanContextFromContext(propagation.Extract(t.Context(), injected))
	if headers["traceparent"] != "" || injected["tenant"] != "example" || !extracted.IsRemote() ||
		extracted.TraceID() != parent.TraceID() || extracted.SpanID() != parent.SpanID() {
		t.Fatalf("unexpected propagation from %v to %v: %v", headers, injected, extracted)
	}
	native := propagation.InjectAMQP(ctx, map[string]any{"count": 2})
	caller, cancel := context.WithCancel(t.Context())
	cancel()
	restored := propagation.ExtractAMQP(caller, native)
	if native["count"] != 2 || restored.Err() != context.Canceled || trace.SpanContextFromContext(restored).TraceID() != parent.TraceID() {
		t.Fatal("AMQP propagation lost the header or the caller context")
	}
}
