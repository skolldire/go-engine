package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/rpc/grpc/client"
)

func main() {
	cfg := client.DefaultConfig()
	cfg.Target = "localhost:50051"
	c, err := client.Open(context.Background(), cfg, client.Dependencies{})
	if err != nil {
		slog.Error("gRPC example failed", "error", err)
		os.Exit(1)
	}
	if err := c.Close(); err != nil {
		slog.Error("gRPC example failed", "error", err)
		os.Exit(1)
	}
	fmt.Println("configured verified gRPC client")
}
