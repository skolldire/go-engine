package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/firehose"
)

type event struct {
	ID   string `json:"event_id"`
	Type string `json:"type"`
}

func main() {
	name := os.Getenv("FIREHOSE_STREAM")
	if name == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	stream, err := firehose.New(session, firehose.Config{StreamName: name})
	if err != nil {
		log.Fatal(err)
	}
	id, err := firehose.PutJSON(ctx, stream, event{ID: "example-42", Type: "order.saved"})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(id)
}
