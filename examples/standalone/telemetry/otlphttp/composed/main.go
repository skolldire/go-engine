package main

import (
	"context"

	"github.com/skolldire/go-engine/telemetry/otlphttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	ctx := context.Background()
	exporter, err := otlphttp.NewTrace(ctx, otlphttp.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := sdktrace.NewBatchSpanProcessor(exporter).Shutdown(ctx); err != nil {
		panic(err)
	}
}
