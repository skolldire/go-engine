package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"

	"github.com/skolldire/go-engine/messaging/kafka"
)

type orderSubscriber interface {
	Subscribe(context.Context, kafka.Handler) error
}

func consumeOrders(ctx context.Context, source orderSubscriber, logger *slog.Logger) error {
	return source.Subscribe(ctx, func(ctx context.Context, msg kafka.Message) error {
		logger.InfoContext(ctx, "order received", "partition", msg.Partition, "offset", msg.Offset)
		return nil
	})
}

func run(ctx context.Context, address string, logger *slog.Logger) (err error) {
	cfg := kafka.DefaultConfig()
	cfg.Brokers, cfg.Topic, cfg.GroupID, cfg.DLQTopic = []string{"localhost:9092"}, "orders", "order-service", "orders-dlq"
	if address != "" {
		cfg.Brokers = []string{address}
	}
	client, err := kafka.New(cfg, kafka.Dependencies{})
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
	if err := run(ctx, os.Getenv("GO_ENGINE_TEST_KAFKA_ADDR"), slog.Default()); err != nil {
		slog.Error("consume orders", "error", err)
		os.Exit(1)
	}
}
