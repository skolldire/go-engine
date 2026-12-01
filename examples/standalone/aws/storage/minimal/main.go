package main

import (
	"context"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/storage/storagetest"
)

func main() {
	ctx := context.Background()
	port := storagetest.New()
	if err := storage.PutJSON(ctx, port, "order", 42); err != nil {
		panic(err)
	}
	_, err := storage.GetJSON[int](ctx, port, "order")
	if err != nil {
		panic(err)
	}
}
