package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/pubsub"
)

func main() {
	session, err := core.Load(context.Background(), core.Config{Region: "us-east-1"})
	if err != nil {
		panic(err)
	}
	cfg := pubsub.DefaultConfig()

	client, err := pubsub.New(session, cfg, pubsub.Dependencies{})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T\n", client)
}
