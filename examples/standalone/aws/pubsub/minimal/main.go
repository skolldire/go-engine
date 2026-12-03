package main

import (
	"context"
	"github.com/skolldire/go-engine/aws/pubsub/pubsubtest"
)

func main() {
	ctx := context.Background()
	port := pubsubtest.New()

	_, err := port.Publish(ctx, "orders", 42, nil)
	if err != nil {
		panic(err)
	}
}
