// Command example demonstrates explicit MongoDB assembly.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/skolldire/go-engine/database/mongodb/native"
	"github.com/skolldire/go-engine/health"
)

func main() {
	ctx := context.Background()
	cfg := mongodb.DefaultConfig()
	cfg.URI = "mongodb://127.0.0.1:27017"
	cfg.Database = "orders"
	live := os.Getenv("GO_ENGINE_TEST_MONGODB_URI")
	if live != "" {
		cfg.URI = live
	}
	c, err := mongodb.Open(ctx, cfg, mongodb.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Disconnect(ctx) }()
	registry, err := health.New(health.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := registry.Register("mongodb", health.CheckerFunc(c.Ping)); err != nil {
		panic(err)
	}
	if live != "" {
		report, err := registry.Ready(ctx)
		if err != nil || !report.Ready {
			panic(fmt.Sprint(report, err))
		}
	}
	fmt.Println("MongoDB health check registered")
}
