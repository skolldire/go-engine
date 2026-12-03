// Command example demonstrates explicit Redis assembly.
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/skolldire/go-engine/database/redis/native"
	"github.com/skolldire/go-engine/health"
)

func main() {
	ctx := context.Background()
	cfg := redis.DefaultConfig()
	live := os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	if live != "" {
		host, port, err := net.SplitHostPort(live)
		if err != nil {
			panic(err)
		}
		cfg.Host, cfg.TLS.Enabled = host, false
		cfg.Port, err = strconv.Atoi(port)
		if err != nil {
			panic(err)
		}
	}
	c, err := redis.Open(ctx, cfg, redis.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Close() }()
	registry, err := health.New(health.DefaultConfig())
	if err != nil {
		panic(err)
	}
	if err := registry.Register("redis", health.CheckerFunc(c.Ping)); err != nil {
		panic(err)
	}
	if live != "" {
		report, err := registry.Ready(ctx)
		if err != nil || !report.Ready {
			panic(fmt.Sprint(report, err))
		}
	}
	fmt.Println("Redis health check registered")
}
