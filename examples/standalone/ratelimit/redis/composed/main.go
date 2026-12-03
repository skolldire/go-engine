package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	redislimit "github.com/skolldire/go-engine/ratelimit/redis"
)

type admission interface {
	Allow(context.Context, string, int) (redislimit.Decision, error)
}

func exportReport(ctx context.Context, limiter admission, tenant string) error {
	decision, err := limiter.Allow(ctx, tenant, 2)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return fmt.Errorf("export quota exhausted; try again in %s", decision.RetryAfter)
	}
	fmt.Println("Report queued")
	return nil
}

func main() {
	addr := os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	client := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1})
	defer func() { _ = client.Close() }()

	config := redislimit.Config{Namespace: "report-exports", RefillInterval: time.Second, Burst: 10}
	limiter, err := redislimit.New(config, redislimit.Dependencies{Client: client})
	if err != nil {
		panic(err)
	}
	if addr == "" {
		fmt.Println("Set GO_ENGINE_TEST_REDIS_ADDR to try the export policy")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := exportReport(ctx, limiter, "tenant-a"); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
