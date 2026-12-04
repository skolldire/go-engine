// Package kinesistest provides configurable doubles for kinesis tests.
package kinesistest

import (
	"context"

	"github.com/skolldire/go-engine/aws/kinesis"
)

// Stream delegates operations to the callbacks configured by the test.
type Stream[T any] struct {
	PublishJSONFunc func(ctx context.Context, key string, value T, after ...kinesis.Position) (kinesis.Position, error)
	ConsumeFunc     func(ctx context.Context, checkpoints kinesis.CheckpointStore, handle func(context.Context, kinesis.Record[T]) error) error
}

// PublishJSON calls the configured function.
func (f Stream[T]) PublishJSON(ctx context.Context, key string, value T, after ...kinesis.Position) (kinesis.Position, error) {
	return f.PublishJSONFunc(ctx, key, value, after...)
}

// Consume calls the configured function.
func (f Stream[T]) Consume(ctx context.Context, checkpoints kinesis.CheckpointStore, handle func(context.Context, kinesis.Record[T]) error) error {
	return f.ConsumeFunc(ctx, checkpoints, handle)
}
