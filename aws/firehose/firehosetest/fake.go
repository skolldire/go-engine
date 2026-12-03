// Package firehosetest provides configurable doubles for firehose tests.
package firehosetest

import (
	"context"
)

// DeliveryStream adapts a test function to the application port.
type DeliveryStream[T any] func(ctx context.Context, value T) (string, error)

// PutJSON calls the configured function.
func (f DeliveryStream[T]) PutJSON(ctx context.Context, value T) (string, error) {
	return f(ctx, value)
}
