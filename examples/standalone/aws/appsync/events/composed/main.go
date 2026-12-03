package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/appsync/events"
	"github.com/skolldire/go-engine/aws/core"
)

type OrderSaved struct {
	ID string `json:"id"`
}

func main() {
	endpoint := os.Getenv("APPSYNC_EVENTS_ENDPOINT")
	if endpoint == "" {
		return
	}
	if err := run(context.Background(), endpoint); err != nil {
		slog.Error("Publish order update", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, endpoint string) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	client, err := events.New[OrderSaved](session, events.Config{Endpoint: endpoint}, events.Dependencies{})
	if err != nil {
		return err
	}
	return client.Publish(ctx, "/orders/42", OrderSaved{ID: "42"})
}
