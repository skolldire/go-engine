// Package llmotel decorates LLM capabilities with content-free GenAI telemetry.
package llmotel

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/skolldire/go-engine/llm"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	"go.opentelemetry.io/otel/semconv/v1.41.0/genaiconv"
	"go.opentelemetry.io/otel/trace"
)

// Config supplies low-cardinality metadata for an instrumented provider.
type Config struct{ Provider, Model string }

// Decorator holds injected instrumentation with no global dependencies.
type Decorator struct {
	cfg      Config
	tracer   trace.Tracer
	duration metric.Float64Histogram
	tokens   metric.Int64Histogram
}

// New creates a decorator. The meter is optional.
func New(cfg Config, tracer trace.Tracer, meter metric.Meter) (Decorator, error) {
	if cfg.Provider == "" || cfg.Model == "" || tracer == nil {
		return Decorator{}, &llm.ConfigError{Field: "telemetry", Reason: "requires provider, model and tracer"}
	}
	out := Decorator{cfg: cfg, tracer: tracer}
	if meter != nil {
		var err error
		out.duration, err = meter.Float64Histogram("gen_ai.client.operation.duration", metric.WithUnit("s"))
		if err != nil {
			return Decorator{}, err
		}
	}
	return out, nil
}

// WithTokenUsage returns a copy that records reported positive token counts
// once per decorated operation. It does not estimate missing counts or cost.
func (d Decorator) WithTokenUsage(meter metric.Meter) (Decorator, error) {
	if meter == nil || d.tracer == nil {
		return d, &llm.ConfigError{Field: "telemetry", Reason: "requires a configured decorator and meter"}
	}
	instrument, err := genaiconv.NewClientTokenUsage(meter)
	if err != nil {
		return d, err
	}
	d.tokens = instrument.Int64Histogram
	return d, nil
}

type observation struct {
	owner   Decorator
	span    trace.Span
	attrs   []attribute.KeyValue
	started time.Time
	first   bool
}

func (d Decorator) start(ctx context.Context, operation string) (context.Context, *observation) {
	attrs := []attribute.KeyValue{semconv.GenAIProviderNameKey.String(d.cfg.Provider),
		semconv.GenAIOperationNameKey.String(operation), semconv.GenAIRequestModelKey.String(d.cfg.Model)}
	start := time.Now()
	ctx, span := d.tracer.Start(ctx, operation+" "+d.cfg.Model, trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(attrs...))
	return ctx, &observation{owner: d, span: span, attrs: attrs, started: start}
}

func (o *observation) observeFirst() {
	if !o.first {
		o.first = true
		o.span.SetAttributes(attribute.Float64("gen_ai.response.time_to_first_chunk", time.Since(o.started).Seconds()))
	}
}

func (o *observation) end(ctx context.Context, s llm.Summary, err error) {
	defer o.span.End()
	attrs := o.attrs
	if s.Model != "" {
		attrs = append(attrs, semconv.GenAIResponseModelKey.String(s.Model))
	}
	if s.FinishReason != "" {
		o.span.SetAttributes(semconv.GenAIResponseFinishReasonsKey.StringSlice([]string{s.FinishReason}))
	}
	if s.Usage != nil {
		o.span.SetAttributes(semconv.GenAIUsageInputTokensKey.Int(s.Usage.InputTokens), semconv.GenAIUsageOutputTokensKey.Int(s.Usage.OutputTokens))
	}
	if err != nil {
		kind := "error"
		switch {
		case errors.Is(err, context.Canceled):
			kind = "cancelled"
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, llm.ErrTimeout):
			kind = "timeout"
		case errors.Is(err, llm.ErrThrottled):
			kind = "throttled"
		case errors.Is(err, llm.ErrFiltered):
			kind = "filtered"
		case errors.Is(err, llm.ErrRefused):
			kind = "refused"
		case errors.Is(err, llm.ErrTruncated):
			kind = "truncated"
		case errors.Is(err, llm.ErrUnsupported):
			kind = "unsupported"
		case errors.Is(err, llm.ErrInvalidResponse):
			kind = "invalid_response"
		}
		o.span.SetStatus(codes.Error, "")
		attrs = append(attrs, semconv.ErrorTypeKey.String(kind))
	}
	o.span.SetAttributes(attrs...)
	if o.owner.tokens != nil && s.Usage != nil {
		record := func(kind attribute.KeyValue, n int) {
			if n > 0 {
				o.owner.tokens.Record(ctx, int64(n), metric.WithAttributes(append(attrs, kind)...))
			}
		}
		record(semconv.GenAITokenTypeInput, s.Usage.InputTokens)
		record(semconv.GenAITokenTypeOutput, s.Usage.OutputTokens)
	}
	if o.owner.duration != nil {
		o.owner.duration.Record(ctx, time.Since(o.started).Seconds(), metric.WithAttributes(attrs...))
	}
}

type structured struct {
	Decorator
	provider llm.StructuredProvider
}

// Structured instruments a structured response provider.
func (d Decorator) Structured(p llm.StructuredProvider) llm.StructuredProvider {
	return structured{d, p}
}

func (w structured) ConverseStructured(ctx context.Context, in llm.Input, opts llm.GenerationOptions) (json.RawMessage, llm.Summary, error) {
	ctx, o := w.start(ctx, "chat")
	body, summary, err := w.provider.ConverseStructured(ctx, in, opts)
	o.end(ctx, summary, err)
	return body, summary, err
}

type turns struct {
	Decorator
	provider llm.TurnProvider
}

// Turns instruments tool-enabled and multimodal conversation.
func (d Decorator) Turns(p llm.TurnProvider) llm.TurnProvider { return turns{d, p} }

func (w turns) CompleteTurn(ctx context.Context, in llm.TurnRequest) (llm.TurnResult, error) {
	ctx, o := w.start(ctx, "chat")
	result, err := w.provider.CompleteTurn(ctx, in)
	o.end(ctx, result.Summary, err)
	return result, err
}

func (w turns) StreamTurn(ctx context.Context, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	if yield == nil {
		return llm.TurnResult{}, &llm.ConfigError{Field: "yield", Reason: "requires a callback"}
	}
	ctx, o := w.start(ctx, "chat")
	result, err := w.provider.StreamTurn(ctx, in, func(fragment llm.Fragment) error {
		if fragment.Text != "" || fragment.ToolName != "" || fragment.Arguments != "" {
			o.observeFirst()
		}
		return yield(fragment)
	})
	o.end(ctx, result.Summary, err)
	return result, err
}

type embeddings struct {
	Decorator
	provider llm.Embedder
}

// Embeddings instruments the embedding port, preserving batch responses.
func (d Decorator) Embeddings(p llm.Embedder) llm.Embedder { return embeddings{d, p} }

func (w embeddings) Embed(ctx context.Context, in llm.EmbeddingRequest) (llm.EmbeddingResponse, error) {
	ctx, o := w.start(ctx, "embeddings")
	result, err := w.provider.Embed(ctx, in)
	o.end(ctx, llm.Summary{Model: result.Model, Usage: result.Usage}, err)
	return result, err
}

type chat struct {
	Decorator
	provider llm.ChatProvider
}

// Chat instruments plain chat and streaming calls without collecting content.
func (d Decorator) Chat(p llm.ChatProvider) llm.ChatProvider { return chat{d, p} }

func (w chat) Chat(ctx context.Context, r llm.ChatRequest) (llm.ChatResponse, error) {
	ctx, o := w.start(ctx, "chat")
	v, err := w.provider.Chat(ctx, r)
	o.end(ctx, v.Summary, err)
	return v, err
}

func (w chat) Stream(ctx context.Context, r llm.ChatRequest, yield func(string) error) (llm.Summary, error) {
	if yield == nil {
		return llm.Summary{}, &llm.ConfigError{Field: "yield", Reason: "requires a callback"}
	}
	ctx, o := w.start(ctx, "chat")
	v, err := w.provider.Stream(ctx, r, func(s string) error {
		if s != "" {
			o.observeFirst()
		}
		return yield(s)
	})
	o.end(ctx, v, err)
	return v, err
}
