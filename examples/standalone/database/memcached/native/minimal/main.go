// Command example demonstrates explicit Memcached assembly.
package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/database/memcached/native"
)

func main() {
	ctx := context.Background()
	cfg := memcached.DefaultConfig()
	c, err := memcached.Open(ctx, cfg, memcached.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Close() }()
	fmt.Printf("Memcached client initialized: %T\n", c.Native())
}
