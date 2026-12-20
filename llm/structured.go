package llm

import (
	"context"
	"encoding/json"
	"errors"
	"math"
)

// Generation failures are inspectable with errors.Is.
var (
	ErrUnsupported = errors.New("llm: unsupported capability or setting")
	ErrTruncated   = errors.New("llm: response truncated")
	ErrRefused     = errors.New("llm: response refused")
	ErrFiltered    = errors.New("llm: response filtered")
	ErrTimeout     = errors.New("llm: request timed out")
)

// GenerationOptions preserves unset values independently of explicit zero.
type GenerationOptions struct {
	MaxTokens   *int32
	Temperature *float64
}

// Validate checks provider-neutral generation bounds.
func (o GenerationOptions) Validate() error {
	if o.MaxTokens != nil && *o.MaxTokens < 0 {
		return &ConfigError{"max_tokens", "must be nonnegative"}
	}
	if t := o.Temperature; t != nil && (math.IsNaN(*t) || *t < 0 || *t > 1) {
		return &ConfigError{"temperature", "must be between 0 and 1"}
	}
	return nil
}

// StructuredProvider returns structured output and completion metadata.
type StructuredProvider interface {
	ConverseStructured(context.Context, Input, GenerationOptions) (json.RawMessage, Summary, error)
}

// StructuredResult contains the validated value and reported completion metadata.
type StructuredResult[T any] struct {
	Value T
	Summary
}

// ConverseJSONWithUsage requests and validates a structured response.
func ConverseJSONWithUsage[T any](ctx context.Context, provider StructuredProvider, req Request[T], options GenerationOptions) (StructuredResult[T], error) {
	var out StructuredResult[T]
	if ctx == nil || provider == nil || req.Validate == nil {
		return out, &ConfigError{"request", "requires a context, provider and result validator"}
	}
	if err := req.Input.Validate(); err != nil {
		return out, err
	}
	if err := options.Validate(); err != nil {
		return out, err
	}
	schema, err := compileSchema(req.Schema)
	if err != nil {
		return out, err
	}
	body, summary, err := provider.ConverseStructured(ctx, req.Input, options)
	out.Summary = summary
	if err != nil {
		return out, err
	}
	if len(body) > 64<<10 {
		return out, ErrInvalidResponse
	}
	if err := enforceSchema(schema, body); err != nil {
		return out, err
	}
	out.Value, err = decodeResult(body, req.Validate)
	return out, err
}

// Failure preserves a provider error for inspection without including it in
// the default error message.
type Failure struct {
	Class error
	Cause error
}

func (e *Failure) Error() string { return e.Class.Error() }
func (e *Failure) Unwrap() []error {
	if e.Cause == nil {
		return []error{e.Class}
	}
	return []error{e.Class, e.Cause}
}

// IsCorrectableResponse identifies invalid output without a terminal failure.
// It does not authorize retrying a request or repeating an external effect.
func IsCorrectableResponse(err error) bool {
	if !errors.Is(err, ErrInvalidResponse) {
		return false
	}
	for _, terminal := range []error{ErrRefused, ErrFiltered, ErrTruncated, ErrUnsupported, ErrInvalidInput, ErrTimeout, ErrThrottled, context.Canceled, context.DeadlineExceeded} {
		if errors.Is(err, terminal) {
			return false
		}
	}
	return true
}
