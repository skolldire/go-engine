package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"

	"github.com/skolldire/go-engine/messaging/rabbitmq"
)

type orderSubscriber interface {
	Consume(context.Context, string, rabbitmq.FailurePolicy, rabbitmq.Handler) error
}

func consumeOrders(ctx context.Context, source orderSubscriber, logger *slog.Logger) error {
	return source.Consume(ctx, "orders", rabbitmq.DeadLetter, func(ctx context.Context, d rabbitmq.Delivery) error {
		logger.InfoContext(ctx, "order received", "message_id", d.ID)
		return nil
	})
}

func run(ctx context.Context, address string, logger *slog.Logger) (err error) {
	cfg := rabbitmq.DefaultConfig()
	cfg.URL = address
	if address == "" {
		cfg.URL = "amqp://localhost"
	}
	client, err := rabbitmq.New(cfg, rabbitmq.Dependencies{})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, client.Close()) }()
	if address == "" {
		return nil
	}
	return consumeOrders(ctx, client, logger)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Getenv("GO_ENGINE_TEST_RABBITMQ_URL"), slog.Default()); err != nil {
		slog.Error("consume orders", "error", err)
		os.Exit(1)
	}
}
