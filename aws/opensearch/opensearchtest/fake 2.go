// Package opensearchtest provides configurable doubles for opensearch tests.
package opensearchtest

import (
	"context"

	"github.com/skolldire/go-engine/aws/opensearch"
)

// Index delegates operations to the callbacks configured by the test.
type Index[T any] struct {
	IndexFunc  func(ctx context.Context, id string, document T) error
	SearchFunc func(ctx context.Context, query opensearch.Query) ([]opensearch.Hit[T], error)
}

// Index calls the configured function.
func (f Index[T]) Index(ctx context.Context, id string, document T) error {
	return f.IndexFunc(ctx, id, document)
}

// Search calls the configured function.
func (f Index[T]) Search(ctx context.Context, query opensearch.Query) ([]opensearch.Hit[T], error) {
	return f.SearchFunc(ctx, query)
}
