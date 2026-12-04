// Package dynamodbstreamstest provides configurable doubles for dynamodbstreams tests.
package dynamodbstreamstest

import (
	"context"

	"github.com/skolldire/go-engine/aws/dynamodbstreams"
)

// Stream delegates operations to the callbacks configured by the test.
type Stream[T any] struct {
	ConsumeFunc func(ctx context.Context, checkpoints dynamodbstreams.CheckpointStore, handle func(context.Context, dynamodbstreams.Change[T]) error) error
	TableName   string
}

// Consume calls the configured function.
func (f Stream[T]) Consume(ctx context.Context, checkpoints dynamodbstreams.CheckpointStore, handle func(context.Context, dynamodbstreams.Change[T]) error) error {
	return f.ConsumeFunc(ctx, checkpoints, handle)
}

// Table returns the configured value.
func (f Stream[T]) Table() string {
	return f.TableName
}
