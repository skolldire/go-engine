package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

type Reply struct {
	Category string `json:"category"`
}

func main() {
	if os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT") == "" {
		fmt.Println("Set GO_ENGINE_AWS_EMULATOR_ENDPOINT to run this example against AWS Emulator.")
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		log.Fatal(err)
	}
	provider, err := bedrock.New(native)
	if err != nil {
		log.Fatal(err)
	}
	result, err := llm.ConverseJSON(ctx, provider, llm.Request[Reply]{
		Input: llm.Input{
			Prompt: "Classify a duplicate charge.",
			Schema: []byte(`{"type":"object","properties":{"category":{"type":"string","enum":["billing"]}},"required":["category"],"additionalProperties":false}`),
		},
		Validate: func(reply Reply) error {
			if reply.Category != "billing" {
				return errors.New("unexpected category")
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Category)
}
