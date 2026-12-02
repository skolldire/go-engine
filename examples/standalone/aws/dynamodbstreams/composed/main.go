package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
)

type order struct {
	ID string `dynamodbav:"id"`
}

func main() {
	name := os.Getenv("DYNAMODB_STREAM_TABLE")
	if name == "" {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	client, err := dynamodbstreams.New(session, dynamodbstreams.Config{Table: name})
	if err != nil {
		log.Fatal(err)
	}
	err = dynamodbstreams.Consume(ctx, client, nil, func(_ context.Context, change dynamodbstreams.Change[order]) error {
		log.Printf("%s %s", change.Operation, change.Key.ID)
		return nil
	})
	if err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
