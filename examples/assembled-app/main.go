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
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/telemetry/otel"
)

func main() {
	var paths []string
	flag.Func("config", "configuration file relative to the current directory (repeatable)", func(path string) error {
		paths = append(paths, path)
		return nil
	})
	flag.Parse()
	if len(paths) == 0 {
		paths = []string{"application.yaml"}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, paths...); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func localSettings(paths ...string) (config.Source, error) {
	settings := viper.DefaultConfig()
	settings.Files = paths
	return viper.New(settings, viper.Dependencies{FS: os.DirFS(".")})
}

func run(ctx context.Context, paths ...string) (err error) {
	source, err := localSettings(paths...)
	if err != nil {
		return err
	}
	var stack engine.Stack
	defer func() {
		stopCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stop()
		err = errors.Join(err, stack.Close(stopCtx))
	}()
	app, err := open(ctx, source, &stack, otel.Dependencies{})
	if err != nil {
		return err
	}
	return app.Run(ctx)
}
