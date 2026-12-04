// Package s3vectorstest provides configurable doubles for s3vectors tests.
package s3vectorstest

import (
	"context"

	"github.com/skolldire/go-engine/aws/s3vectors"
)

// Index delegates operations to the callbacks configured by the test.
type Index[M any] struct {
	PutFunc         func(ctx context.Context, vector s3vectors.Vector[M]) error
	GetMetadataFunc func(ctx context.Context, key string) (M, error)
	QueryFunc       func(ctx context.Context, query s3vectors.Query) ([]s3vectors.Hit[M], error)
	Dimensions      int
}

// Put calls the configured function.
func (f Index[M]) Put(ctx context.Context, vector s3vectors.Vector[M]) error {
	return f.PutFunc(ctx, vector)
}

// GetMetadata calls the configured function.
func (f Index[M]) GetMetadata(ctx context.Context, key string) (M, error) {
	return f.GetMetadataFunc(ctx, key)
}

// Query calls the configured function.
func (f Index[M]) Query(ctx context.Context, query s3vectors.Query) ([]s3vectors.Hit[M], error) {
	return f.QueryFunc(ctx, query)
}

// Dimension returns the configured value.
func (f Index[M]) Dimension() int {
	return f.Dimensions
}
