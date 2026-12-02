package main

import (
	"context"
	"log/slog"
	"os"

	adapter "github.com/skolldire/go-engine/aws/appsync/events"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/appsync/events"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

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
	doc := source{"aws": map[string]any{"appsync": map[string]any{"events": map[string]any{"instances": map[string]any{
		"order-updates": map[string]any{"endpoint": endpoint},
	}}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		return err
	}
	client, err := events.Open[OrderSaved](ctx, snapshot, session, events.Config{Instance: "order-updates"}, adapter.Dependencies{})
	if err != nil {
		return err
	}
	return client.Publish(ctx, "/orders/42", OrderSaved{ID: "42"})
}
