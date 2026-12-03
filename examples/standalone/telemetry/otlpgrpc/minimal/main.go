package main

import (
	"context"

	"github.com/skolldire/go-engine/telemetry/otlpgrpc"
)

func main() {
	ctx := context.Background()
	exporter, err := otlpgrpc.NewTrace(ctx, otlpgrpc.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := exporter.Shutdown(ctx); err != nil {
		panic(err)
	}
}
