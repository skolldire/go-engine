// Package eventstest provides configurable doubles for events tests.
package eventstest

import (
	"context"

	"github.com/skolldire/go-engine/aws/appsync/events"
)

// Publisher adapts a test function to the application port.
type Publisher[T any] func(ctx context.Context, channel events.Channel, event T) error

// Publish calls the configured function.
func (f Publisher[T]) Publish(ctx context.Context, channel events.Channel, event T) error {
	return f(ctx, channel, event)
}
