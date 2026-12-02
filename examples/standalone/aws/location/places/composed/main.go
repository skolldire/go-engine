package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/location/places"
)

func main() {
	address := os.Getenv("PLACE_QUERY")
	if address == "" {
		return
	}
	if err := run(context.Background(), address); err != nil {
		slog.Error("Look up address", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, address string) error {
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	client, err := places.New(session, places.DefaultConfig(), places.Dependencies{})
	if err != nil {
		return err
	}
	hits, err := client.Geocode(ctx, places.GeocodeQuery{Text: address})
	if err != nil {
		return err
	}
	slog.Info("Address candidates", "count", len(hits))
	return nil
}
