package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/messaging/rabbitmq"
)

func publish(ctx context.Context, address string) (err error) {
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
	return client.Publish(ctx, rabbitmq.Message{RoutingKey: "orders", Body: []byte("created")})
}

func main() {
	if err := publish(context.Background(), os.Getenv("GO_ENGINE_TEST_RABBITMQ_URL")); err != nil {
		slog.Error("publish order", "error", err)
		os.Exit(1)
	}
}
