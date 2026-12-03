package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/comprehend"
	"github.com/skolldire/go-engine/aws/core"
)

func main() {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: endpoint})
	if err != nil {
		log.Fatal(err)
	}
	client, err := comprehend.New(session, comprehend.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.DetectSentiment(ctx, "Thank you for the excellent support.")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%s %+v", result.Sentiment, result.Scores)
}
