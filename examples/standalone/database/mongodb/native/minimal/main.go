// Command example demonstrates explicit MongoDB assembly.
package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/database/mongodb/native"
)

func main() {
	ctx := context.Background()
	cfg := mongodb.DefaultConfig()
	cfg.URI = "mongodb://127.0.0.1:27017"
	cfg.Database = "orders"
	c, err := mongodb.Open(ctx, cfg, mongodb.Dependencies{})
	if err != nil {
		panic(err)
	}
	defer func() { _ = c.Disconnect(ctx) }()
	fmt.Printf("MongoDB client initialized: %T\n", c.Native())
}
