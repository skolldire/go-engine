package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	redislimit "github.com/skolldire/go-engine/ratelimit/redis"
)

func main() {
	addr := os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	client := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1})
	defer func() { _ = client.Close() }()

	limiter, err := redislimit.New(redislimit.DefaultConfig(), redislimit.Dependencies{Client: client})
	if err != nil {
		panic(err)
	}
	if addr == "" {
		fmt.Println("Set GO_ENGINE_TEST_REDIS_ADDR to check a shared budget")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	decision, err := limiter.Allow(ctx, "tenant-a", 1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("allowed=%v retry_after=%s\n", decision.Allowed, decision.RetryAfter)
}
