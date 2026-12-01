package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
)

func main() {
	session, err := core.Load(context.Background(), core.Config{Region: "us-east-1"})
	if err != nil {
		panic(err)
	}
	cfg := storage.DefaultConfig()
	cfg.Bucket = "orders"
	client, err := storage.New(session, cfg, storage.Dependencies{})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T\n", client)
}
