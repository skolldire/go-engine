package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/skolldire/go-engine/messaging/kafka"
)

type subscription func(context.Context, kafka.Handler) error

func (s subscription) Subscribe(ctx context.Context, handler kafka.Handler) error {
	return s(ctx, handler)
}

func TestConsumeOrders(t *testing.T) {
	failure := errors.New("transport stopped")
	source := subscription(func(ctx context.Context, handler kafka.Handler) error {
		if err := handler(ctx, kafka.Message{Partition: 2, Offset: 20}); err != nil {
			return err
		}
		return failure
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := consumeOrders(t.Context(), source, logger); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
