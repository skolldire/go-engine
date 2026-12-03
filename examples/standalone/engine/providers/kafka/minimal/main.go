package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/json"
	"github.com/skolldire/go-engine/engine"
	provider "github.com/skolldire/go-engine/engine/providers/kafka"
	broker "github.com/skolldire/go-engine/messaging/kafka"
)

const settings = `{"kafka":{"instances":{"orders":{"brokers":["localhost:9092"],"topic":"orders"},"billing":{"brokers":["localhost:9092"],"topic":"billing"}}}}`

func run(ctx context.Context) (err error) {
	cfg := json.DefaultConfig()
	cfg.Path = "application.json"
	src, err := json.New(cfg, json.Dependencies{
		Reader: func(context.Context) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(settings)), nil
		},
	})
	if err != nil {
		return err
	}
	snap, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{src}})
	if err != nil {
		return err
	}
	client, err := provider.New(snap, "orders", broker.Dependencies{})
	if err != nil {
		return err
	}
	return client.Close()
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("build instances", "error", err)
		os.Exit(1)
	}
}
