package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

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
	names, err := engine.InstanceNames(snap, provider.ConfigKey)
	if err != nil {
		return err
	}
	var stack engine.Stack
	defer func() {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		err = errors.Join(err, stack.Close(shutdown))
	}()
	for _, name := range names {
		client, err := provider.New(snap, name, broker.Dependencies{})
		if err != nil {
			return err
		}
		if err := stack.Defer(name, func(context.Context) error { return client.Close() }); err != nil {
			return errors.Join(err, client.Close())
		}
	}
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("build instances", "error", err)
		os.Exit(1)
	}
}
