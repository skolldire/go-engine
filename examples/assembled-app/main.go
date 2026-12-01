package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/yaml"
	"github.com/skolldire/go-engine/engine"
)

func main() {
	path := flag.String("config", "application.yaml", "configuration file relative to the current directory")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *path); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, path string) (err error) {
	settings := yaml.DefaultConfig()
	settings.Path = path
	source, err := yaml.New(settings, yaml.Dependencies{FS: os.DirFS(".")})
	if err != nil {
		return err
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		return err
	}
	var stack engine.Stack
	defer func() {
		stopCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stop()
		err = errors.Join(err, stack.Close(stopCtx))
	}()
	app, err := open(ctx, snapshot, &stack)
	if err != nil {
		return err
	}
	return app.Run(ctx)
}
