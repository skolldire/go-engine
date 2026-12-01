// Command example demonstrates explicit Redis assembly.
package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/database/redis/native"
)

func main() {
	ctx := context.Background()
	cfg := redis.DefaultConfig()
	c, err := redis.Open(ctx, cfg, redis.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Close() }()
	fmt.Printf("Redis client initialized: %T\n", c.Native())
}
