package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/skolldire/go-engine/messaging/rabbitmq"
)

type subscription func(context.Context, string, rabbitmq.FailurePolicy, rabbitmq.Handler) error

func (s subscription) Consume(ctx context.Context, queue string, policy rabbitmq.FailurePolicy, handler rabbitmq.Handler) error {
	return s(ctx, queue, policy, handler)
}

func TestConsumeOrders(t *testing.T) {
	failure := errors.New("transport stopped")
	source := subscription(func(ctx context.Context, queue string, policy rabbitmq.FailurePolicy, handler rabbitmq.Handler) error {
		if queue != "orders" || policy != rabbitmq.DeadLetter {
			t.Fatalf("queue=%s policy=%v", queue, policy)
		}
		if err := handler(ctx, rabbitmq.Delivery{ID: "order-1"}); err != nil {
			return err
		}
		return failure
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := consumeOrders(t.Context(), source, logger); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
