package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
)

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	cfg := eventbridge.DefaultConfig()
	cfg.Source = "orders.example"
	bus := os.Getenv("GO_ENGINE_EVENT_BUS")
	if bus != "" {
		cfg.Bus = bus
	}
	publisher, err := eventbridge.New(session, cfg, eventbridge.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	if bus != "" {
		if _, err := publisher.Publish(ctx, "order.created", map[string]string{"id": "42"}); err != nil {
			log.Fatal(err)
		}
	}
}
