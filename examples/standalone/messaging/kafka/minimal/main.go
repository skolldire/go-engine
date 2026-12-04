package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/messaging/kafka"
)

func publish(ctx context.Context, address string) (err error) {
	cfg := kafka.DefaultConfig()
	cfg.Brokers, cfg.Topic = []string{"localhost:9092"}, "orders"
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
	return client.Publish(ctx, kafka.Message{Value: []byte("created")})
}

func main() {
	if err := publish(context.Background(), os.Getenv("GO_ENGINE_TEST_KAFKA_ADDR")); err != nil {
		slog.Error("publish order", "error", err)
		os.Exit(1)
	}
}
