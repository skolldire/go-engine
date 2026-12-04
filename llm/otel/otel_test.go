package llmotel

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

type captureTracer struct {
	trace.Tracer
	span *captureSpan
}
type captureSpan struct {
	trace.Span
	attributes []attribute.KeyValue
}

func (s *captureSpan) SetAttributes(attrs ...attribute.KeyValue) {
	s.attributes = append(s.attributes, attrs...)
}

func (t captureTracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	cfg := trace.NewSpanStartConfig(opts...)
	t.span.SetAttributes(cfg.Attributes()...)
	return trace.ContextWithSpan(ctx, t.span), t.span
}

func TestTurnTelemetryOmitsContent(t *testing.T) {
	backing := noop.NewTracerProvider().Tracer("test")
	_, noopSpan := backing.Start(t.Context(), "test")
	span := &captureSpan{Span: noopSpan}
	d, err := New(Config{Provider: "aws.bedrock", Model: "unit"}, captureTracer{Tracer: backing, span: span}, nil)
	if err != nil {
		t.Fatal(err)
	}
	fake := llmtest.New(llmtest.Replies{Turn: llm.TurnResult{Summary: llm.Summary{Model: "unit", FinishReason: "stop", Usage: &llm.Usage{InputTokens: 3, OutputTokens: 4}}},
		Fragments: []llm.Fragment{{Text: "secret output"}},
	})
	_, err = d.Turns(fake).StreamTurn(t.Context(), llm.TurnRequest{Turns: []llm.Turn{{Role: llm.RoleUser, Parts: []llm.Part{{Text: "secret input"}}}}}, func(llm.Fragment) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	keys := make(map[attribute.Key]bool)
	for _, attr := range span.attributes {
		keys[attr.Key] = true
		if strings.Contains(attr.Value.String(), "secret") {
			t.Error("content captured")
		}
	}
	for _, key := range []attribute.Key{"gen_ai.provider.name", "gen_ai.response.time_to_first_chunk", "gen_ai.usage.input_tokens", "gen_ai.response.finish_reasons"} {
		if !keys[key] {
			t.Error("missing", key)
		}
	}
}

func FuzzConfiguration(f *testing.F) {
	f.Add("aws.bedrock", "test")
	f.Fuzz(func(t *testing.T, provider, model string) {
		_, _ = New(Config{Provider: provider, Model: model}, noop.NewTracerProvider().Tracer("test"), nil)
	})
}

func ExampleNew() {
	_, err := New(Config{Provider: "aws.bedrock", Model: "example"}, noop.NewTracerProvider().Tracer("example"), nil)
	fmt.Println(err)
	// Output: <nil>
}
