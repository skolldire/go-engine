package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/location/places"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/location/places"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	address := os.Getenv("PLACE_QUERY")
	if address == "" {
		return
	}
	if err := run(context.Background(), address); err != nil {
		slog.Error("Look up delivery address", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, address string) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	doc := source{"aws": map[string]any{"location": map[string]any{"places": map[string]any{"instances": map[string]any{
		"delivery-addresses": map[string]any{"countries": []string{"USA"}},
	}}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		return err
	}
	client, err := places.Open(ctx, snapshot, session, places.Config{Instance: "delivery-addresses"}, adapter.Dependencies{})
	if err != nil {
		return err
	}
	hits, err := client.Geocode(ctx, adapter.GeocodeQuery{Text: address})
	if err != nil {
		return err
	}
	slog.Info("Delivery address candidates", "count", len(hits))
	return nil
}
