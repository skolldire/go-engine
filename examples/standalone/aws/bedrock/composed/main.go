package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
)

type classification struct {
	Category string `json:"category"`
}

func main() {
	model := os.Getenv("BEDROCK_MODEL")
	if model == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	client, err := bedrock.New(session, bedrock.Config{ModelID: model})
	if err != nil {
		log.Fatal(err)
	}
	result, err := bedrock.ConverseJSON(ctx, client, bedrock.Request[classification]{
		System: "Categorize customer support requests.",
		Prompt: "I was charged twice.",
		Schema: []byte(`{"type":"object","properties":{"category":{"type":"string","enum":["billing","other"]}},"required":["category"],"additionalProperties":false}`),
		Validate: func(result classification) error {
			if result.Category != "billing" && result.Category != "other" {
				return errors.New("invalid category")
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(result.Category)
}
