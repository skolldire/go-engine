// Package bedrocktest provides deterministic replies for applications.
package bedrocktest

import (
	"context"
	"slices"

	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
)

// Embeddings returns configured vectors without using Bedrock.
type Embeddings map[string][]float32

// Embed returns a copy of the configured vector for text.
func (m Embeddings) Embed(ctx context.Context, text string) ([]float32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	vector, ok := m[text]
	if !ok {
		return nil, core.ErrNotFound
	}
	return slices.Clone(vector), nil
}

// Reply returns a deterministic Converse function for dependency injection.
func Reply[T any](value T) func(context.Context, bedrock.Request[T]) (T, error) {
	return func(ctx context.Context, request bedrock.Request[T]) (T, error) {
		var zero T
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		if request.Validate == nil {
			return zero, core.ErrInvalidInput
		}
		if err := request.Validate(value); err != nil {
			return zero, bedrock.ErrInvalidResponse
		}
		return value, nil
	}
}
