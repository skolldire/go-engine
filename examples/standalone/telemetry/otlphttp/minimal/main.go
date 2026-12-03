package main

import (
	"context"

	"github.com/skolldire/go-engine/telemetry/otlphttp"
)

func main() {
	ctx := context.Background()
	exporter, err := otlphttp.NewTrace(ctx, otlphttp.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := exporter.Shutdown(ctx); err != nil {
		panic(err)
	}
}
