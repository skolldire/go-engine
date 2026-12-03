package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/location/routes"
)

func main() {
	if os.Getenv("RUN_ROUTE_ESTIMATE") != "" {
		if err := run(context.Background()); err != nil {
			slog.Error("Estimate route", "error", err)
			os.Exit(1)
		}
	}
}
func run(ctx context.Context) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	client, err := routes.New(session, routes.Config{Origin: &routes.Position{Latitude: 47.61, Longitude: -122.335}}, routes.Dependencies{})
	if err != nil {
		return err
	}
	estimate, err := client.Calculate(ctx, routes.Request{Destination: routes.Position{Latitude: 47.6204, Longitude: -122.3493}})
	if err != nil {
		return err
	}
	slog.Info("Route estimate", "distance_meters", estimate.DistanceMeters, "duration_seconds", estimate.DurationSeconds)
	return nil
}
