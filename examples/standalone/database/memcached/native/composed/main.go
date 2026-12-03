// Command example demonstrates explicit Memcached assembly.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/skolldire/go-engine/database/memcached/native"
	"github.com/skolldire/go-engine/health"
)

func main() {
	ctx := context.Background()
	cfg := memcached.DefaultConfig()
	live := os.Getenv("GO_ENGINE_TEST_MEMCACHED_ADDR")
	if live != "" {
		cfg.Servers = []string{live}
	}
	c, err := memcached.Open(ctx, cfg, memcached.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Close() }()
	registry, err := health.New(health.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := registry.Register("memcached", health.CheckerFunc(c.Ping)); err != nil {
		panic(err)
	}
	if live != "" {
		report, err := registry.Ready(ctx)
		if err != nil || !report.Ready {
			panic(fmt.Sprint(report, err))
		}
	}
	fmt.Println("Memcached health check registered")
}
