package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/location/routes"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/location/routes"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	if os.Getenv("RUN_ROUTE_ESTIMATE") != "" {
		if err := run(context.Background()); err != nil {
			slog.Error("Estimate delivery route", "error", err)
			os.Exit(1)
		}
	}
}
func run(ctx context.Context) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	doc := source{"aws": map[string]any{"location": map[string]any{"routes": map[string]any{"instances": map[string]any{
		"delivery-routes": map[string]any{"origin": map[string]any{"latitude": 47.61, "longitude": -122.335}},
	}}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		return err
	}
	client, err := routes.Open(ctx, snapshot, session, routes.Config{Instance: "delivery-routes"}, adapter.Dependencies{})
	if err != nil {
		return err
	}
	estimate, err := client.Calculate(ctx, adapter.Request{Destination: adapter.Position{Latitude: 47.6204, Longitude: -122.3493}})
	if err != nil {
		return err
	}
	slog.Info("Delivery estimate", "distance_meters", estimate.DistanceMeters, "duration_seconds", estimate.DurationSeconds)
	return nil
}
