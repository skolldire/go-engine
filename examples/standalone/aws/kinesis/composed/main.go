package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/kinesis"
)

type change struct {
	Quantity int `json:"quantity"`
}

func main() {
	name := os.Getenv("KINESIS_STREAM")
	if name == "" {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	stream, err := kinesis.New(session, kinesis.Config{Name: name})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := kinesis.PublishJSON(ctx, stream, "order-42", change{Quantity: 2}); err != nil {
		log.Fatal(err)
	}
	err = kinesis.Consume(ctx, stream, nil, func(_ context.Context, record kinesis.Record[change]) error {
		log.Printf("%s now has %d units", record.Key, record.Value.Quantity)
		return nil
	})
	if err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
