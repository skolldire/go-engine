package main

import (
	"context"

	"github.com/skolldire/go-engine/telemetry/otlpgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	ctx := context.Background()
	exporter, err := otlpgrpc.NewTrace(ctx, otlpgrpc.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := sdktrace.NewBatchSpanProcessor(exporter).Shutdown(ctx); err != nil {
		panic(err)
	}
}
