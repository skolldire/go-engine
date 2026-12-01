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
)

type workerConfig struct{ Name string }

func load(ctx context.Context, settings string) (*config.Snapshot, error) {
	cfg := json.DefaultConfig()
	cfg.Path = "workers.json"
	source, err := json.New(cfg, json.Dependencies{
		Reader: func(context.Context) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(settings)), nil
		},
	})
	if err != nil {
		return nil, err
	}
	return engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
}

func build(ctx context.Context, snap *config.Snapshot, open func(context.Context, workerConfig) (func(context.Context) error, error)) (err error) {
	var stack engine.Stack
	defer func() {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		err = errors.Join(err, stack.Close(shutdown))
	}()
	names, err := engine.InstanceNames(snap, "workers")
	if err != nil {
		return err
	}
	for _, name := range names {
		cfg := workerConfig{Name: name}
		if err := engine.DecodeInstance(snap, "workers", name, &cfg); err != nil {
			return err
		}
		stop, err := open(ctx, cfg)
		if err != nil {
			return err
		}
		if err := stack.Defer(name, stop); err != nil {
			if stop == nil {
				return err
			}
			return errors.Join(err, stop(ctx))
		}
	}
	return nil
}

const appSettings = `{"workers":{"instances":{"a":{},"b":{}}}}`

func main() {
	ctx := context.Background()
	snapshot, err := load(ctx, appSettings)
	if err == nil {
		err = build(ctx, snapshot, func(_ context.Context, cfg workerConfig) (func(context.Context) error, error) {
			return func(ctx context.Context) error {
				slog.InfoContext(ctx, "worker stopped", "name", cfg.Name)
				return nil
			}, nil
		})
	}
	if err != nil {
		slog.Error("run example", "error", err)
		os.Exit(1)
	}
}
