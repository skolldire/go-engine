// Package llm defines a provider-neutral port for validated, typed JSON responses.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

var (
	// ErrInvalidInput identifies an invalid conversation request or configuration.
	ErrInvalidInput = errors.New("llm: invalid input")
	// ErrInvalidResponse identifies an unusable model response.
	ErrInvalidResponse = errors.New("llm: invalid structured response")
)

// ConfigError identifies an invalid configuration or request field.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string {
	return fmt.Sprintf("%s: %s: %s", ErrInvalidInput, e.Field, e.Reason)
}
func (e *ConfigError) Unwrap() error { return ErrInvalidInput }

// Input is a single user prompt with optional system instructions and a JSON object schema.
type Input struct {
	System string
	Prompt string
	Schema json.RawMessage
}

// Validate checks the shared input contract without contacting a provider.
func (in Input) Validate() error {
	if strings.TrimSpace(in.Prompt) == "" || len(in.System)+len(in.Prompt) > 64<<10 ||
		!utf8.ValidString(in.Prompt) || !utf8.ValidString(in.System) {
		return &ConfigError{"prompt", "requires UTF-8 input totaling at most 64 KiB"}
	}
	var shape map[string]any
	if len(in.Schema) > 16<<10 || json.Unmarshal(in.Schema, &shape) != nil || shape["type"] != "object" {
		return &ConfigError{"schema", "requires a JSON object schema of at most 16 KiB"}
	}
	return nil
}

// Provider requests one structured response from a model.
type Provider interface {
	Converse(context.Context, Input) (json.RawMessage, error)
}

// ProviderFunc adapts a function to Provider for composition or testing.
type ProviderFunc func(context.Context, Input) (json.RawMessage, error)

// Converse calls f with the supplied input.
func (f ProviderFunc) Converse(ctx context.Context, input Input) (json.RawMessage, error) {
	return f(ctx, input)
}

// Request pairs model input with application-level validation of the decoded result.
type Request[T any] struct {
	Input
	Validate func(T) error
}

// ConverseJSON asks a provider for one JSON object, decodes it into T and validates it.
func ConverseJSON[T any](ctx context.Context, provider Provider, req Request[T]) (T, error) {
	var zero T
	if ctx == nil || provider == nil || req.Validate == nil {
		return zero, &ConfigError{"request", "requires a context, provider and result validator"}
	}
	if err := req.Input.Validate(); err != nil {
		return zero, err
	}
	body, err := provider.Converse(ctx, req.Input)
	if err != nil {
		return zero, err
	}
	return decodeResult(body, req.Validate)
}

func decodeResult[T any](body []byte, validate func(T) error) (T, error) {
	var zero, value T
	body = bytes.TrimSpace(body)
	if len(body) == 0 || len(body) > 64<<10 || body[0] != '{' || !utf8.Valid(body) {
		return zero, ErrInvalidResponse
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF {
		return zero, ErrInvalidResponse
	}
	if err := validate(value); err != nil {
		return zero, errors.Join(ErrInvalidResponse, err)
	}
	return value, nil
}
